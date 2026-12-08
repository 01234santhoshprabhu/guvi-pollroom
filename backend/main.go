package main

import (
 "context"
 "crypto/rand"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "log"
 "net/http"
 "net/mail"
 "os"
 "strconv"
 "strings"
 "time"

 "github.com/gin-gonic/gin"
 "github.com/redis/go-redis/v9"
 "go.mongodb.org/mongo-driver/bson"
 "go.mongodb.org/mongo-driver/mongo"
 "go.mongodb.org/mongo-driver/mongo/options"
 "golang.org/x/crypto/bcrypt"
)

type App struct { db *mongo.Database; redis *redis.Client }
type Poll struct { ID string `bson:"_id" json:"id"`; Question string `json:"question"`; Options []string `json:"options"` }
func token() string { b:=make([]byte,24); if _,e:=rand.Read(b);e!=nil {panic(e)};return hex.EncodeToString(b) }
func digest(s string) string { return fmt.Sprintf("%x",sha256.Sum256([]byte(s))) }
func fail(c *gin.Context,status int,msg string){c.JSON(status,gin.H{"error":msg})}
func cookie(c *gin.Context,name,value string,ttl int){c.SetSameSite(http.SameSiteLaxMode);c.SetCookie(name,value,ttl,"/","",os.Getenv("COOKIE_SECURE")!="false",true)}
func (a App) auth(c *gin.Context){
 var in struct { Email,Password string }
 if c.ShouldBindJSON(&in)!=nil {fail(c,400,"Enter an email and password.");return}
 email:=strings.ToLower(strings.TrimSpace(in.Email)); addr,e:=mail.ParseAddress(email)
 if e!=nil||addr.Address!=email||len(email)>254||len(in.Password)<8||len(in.Password)>72 {fail(c,400,"Use a valid email and an 8–72 byte password.");return}
 ctx:=c.Request.Context();users:=a.db.Collection("users")
 if c.Param("action")=="signup" {
  hash,e:=bcrypt.GenerateFromPassword([]byte(in.Password),bcrypt.DefaultCost);if e!=nil {fail(c,500,"Password processing failed.");return}
  _,e=users.InsertOne(ctx,bson.M{"_id":email,"hash":string(hash)});if mongo.IsDuplicateKeyError(e){fail(c,409,"Email already registered.");return};if e!=nil{fail(c,503,"Database unavailable.");return}
 } else if c.Param("action")=="login" {
  var user struct{Hash string};e:=users.FindOne(ctx,bson.M{"_id":email}).Decode(&user)
  if e!=nil&&e!=mongo.ErrNoDocuments{fail(c,503,"Database unavailable.");return}
  if e!=nil||bcrypt.CompareHashAndPassword([]byte(user.Hash),[]byte(in.Password))!=nil{fail(c,401,"Check your email and password.");return}
 } else {fail(c,404,"Unknown action.");return}
 key:=token();if a.redis.Set(ctx,"session:"+digest(key),email,24*time.Hour).Err()!=nil{fail(c,503,"Session service unavailable. Try signing in.");return}
 cookie(c,"session",key,86400);c.JSON(200,gin.H{"email":email})
}
func(a App) create(c *gin.Context){
 ctx:=c.Request.Context();key,_:=c.Cookie("session");owner,e:=a.redis.Get(ctx,"session:"+digest(key)).Result()
 if e==redis.Nil{fail(c,401,"Sign in to create a poll.");return};if e!=nil{fail(c,503,"Session service unavailable.");return}
 var p Poll;if c.ShouldBindJSON(&p)!=nil{fail(c,400,"Invalid poll.");return};p.Question=strings.TrimSpace(p.Question)
 if len(p.Question)<1||len([]rune(p.Question))>180||len(p.Options)<2||len(p.Options)>6{fail(c,400,"Enter a question and 2–6 options.");return}
 seen:=map[string]bool{};for i,s:=range p.Options{s=strings.TrimSpace(s);k:=strings.ToLower(s);if s==""||len([]rune(s))>80||seen[k]{fail(c,400,"Use distinct options of 1–80 characters.");return};seen[k]=true;p.Options[i]=s}
 p.ID=token();_,e=a.db.Collection("polls").InsertOne(ctx,bson.M{"_id":p.ID,"question":p.Question,"options":p.Options,"owner":owner});if e!=nil{fail(c,503,"Could not save poll.");return};c.JSON(201,p)
}
func(a App) poll(c *gin.Context)(Poll,bool){var p Poll;e:=a.db.Collection("polls").FindOne(c.Request.Context(),bson.M{"_id":c.Param("id")}).Decode(&p);if e!=nil{if e==mongo.ErrNoDocuments{fail(c,404,"Poll not found.")}else{fail(c,503,"Database unavailable.")};return p,false};return p,true}
func(a App) counts(ctx context.Context,p Poll)([]int,error){
 rows,e:=a.db.Collection("votes").Aggregate(ctx,mongo.Pipeline{bson.D{{Key:"$match",Value:bson.M{"poll":p.ID}}},bson.D{{Key:"$group",Value:bson.M{"_id":"$choice","n":bson.M{"$sum":1}}}}});if e!=nil{return nil,e};defer rows.Close(ctx)
 result:=make([]int,len(p.Options));for rows.Next(ctx){var row struct{Choice int `bson:"_id"`;N int};if e=rows.Decode(&row);e!=nil{return nil,e};if row.Choice>=0&&row.Choice<len(result){result[row.Choice]=row.N}};return result,rows.Err()
}
func(a App) view(c *gin.Context){p,ok:=a.poll(c);if !ok{return};v,e:=c.Cookie("voter");if e!=nil||len(v)!=48{v=token();cookie(c,"voter",v,31536000)}
 var vote struct{Choice int};choice:=-1;e=a.db.Collection("votes").FindOne(c.Request.Context(),bson.M{"_id":p.ID+digest(v)}).Decode(&vote);if e==nil{choice=vote.Choice}else if e!=mongo.ErrNoDocuments{fail(c,503,"Could not load ballot.");return}
 counts,e:=a.counts(c.Request.Context(),p);if e!=nil{fail(c,503,"Could not load results.");return};c.JSON(200,gin.H{"poll":p,"counts":counts,"choice":choice})
}
func(a App) vote(c *gin.Context){p,ok:=a.poll(c);if !ok{return};var in struct{Choice *int};v,_:=c.Cookie("voter")
 if c.ShouldBindJSON(&in)!=nil||in.Choice==nil||*in.Choice<0||*in.Choice>=len(p.Options)||len(v)!=48{fail(c,400,"Open the poll and choose a listed option.");return}
 ctx:=c.Request.Context();_,e:=a.db.Collection("votes").InsertOne(ctx,bson.M{"_id":p.ID+digest(v),"poll":p.ID,"choice":*in.Choice})
 if mongo.IsDuplicateKeyError(e){fail(c,409,"This browser already voted.");return};if e!=nil{fail(c,503,"Vote could not be saved.");return}
 if e=a.redis.Publish(ctx,"poll:"+p.ID,"changed").Err();e!=nil{log.Print("Live notification delayed: ",e)};c.Status(204)
}
func(a App) events(c *gin.Context){
 p,ok:=a.poll(c);if !ok{return};ctx:=c.Request.Context();sub:=a.redis.Subscribe(ctx,"poll:"+p.ID);defer sub.Close();if _,e:=sub.Receive(ctx);e!=nil{fail(c,503,"Live connection unavailable.");return};ch:=sub.Channel()
 c.Header("Content-Type","text/event-stream");c.Header("Cache-Control","no-cache");c.Header("X-Accel-Buffering","no");tick:=time.NewTicker(15*time.Second);defer tick.Stop()
 for {counts,e:=a.counts(ctx,p);if e!=nil{return};data,_:=json.Marshal(counts);if _,e=fmt.Fprintf(c.Writer,"data: %s\n\n",data);e!=nil{return};c.Writer.Flush()
 select{case <-ctx.Done():return;case _,open:=<-ch:if !open{return};case <-tick.C:}}
}
func main(){ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 m,e:=mongo.Connect(ctx,options.Client().ApplyURI(os.Getenv("MONGO_URI")));if e!=nil{log.Fatal(e)};db:=m.Database("pollroom")
 _,e=db.Collection("votes").Indexes().CreateOne(ctx,mongo.IndexModel{Keys:bson.D{{Key:"poll",Value:1}}});if e!=nil{log.Fatal(e)}
 ro,e:=redis.ParseURL(os.Getenv("REDIS_URL"));if e!=nil{log.Fatal(e)};a:=App{db,redis.NewClient(ro)};if e=a.redis.Ping(ctx).Err();e!=nil{log.Fatal(e)}
 r:=gin.Default();r.Use(func(c *gin.Context){if c.Request.Method=="POST"{if c.ContentType()!="application/json"{c.AbortWithStatus(415);return};c.Request.Body=http.MaxBytesReader(c.Writer,c.Request.Body,8192)};c.Next()})
 r.POST("/api/auth/:action",a.auth);r.POST("/api/polls",a.create);r.GET("/api/polls/:id",a.view);r.POST("/api/polls/:id/votes",a.vote);r.GET("/api/polls/:id/events",a.events)
 r.Static("/assets","./web/assets");r.GET("/",func(c *gin.Context){c.File("./web/index.html")});r.GET("/p/:id",func(c *gin.Context){c.File("./web/index.html")});port:=os.Getenv("PORT");if _,e:=strconv.Atoi(port);e!=nil{port="8080"};log.Fatal(r.Run(":"+port))
}
