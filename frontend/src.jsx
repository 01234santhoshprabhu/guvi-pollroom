import React,{useState,useEffect} from 'react';
import {createRoot} from 'react-dom/client';
import './style.css';

async function api(path,data){
 const response=await fetch('/api/'+path,data===undefined?{}:{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)});
 if(!response.ok)throw new Error((await response.json().catch(()=>({}))).error||'Request failed. Please try again.');
 return response.status===204?null:response.json();
}
function Home(){
 const [mode,setMode]=useState('signup'),[user,setUser]=useState(''),[error,setError]=useState(''),[busy,setBusy]=useState(false),[options,change]=useState(['','']);
 async function submit(e){e.preventDefault();if(busy)return;const form=new FormData(e.currentTarget);setBusy(true);setError('');
 try{if(user){const p=await api('polls',{question:form.get('question'),options});location.assign('/p/'+p.id)}
 else{const u=await api('auth/'+mode,{email:form.get('email'),password:form.get('password')});setUser(u.email)}}catch(e){setError(e.message)}finally{setBusy(false)}}
 return <><h1>{user?'Ask the room.':'Every vote counts.'}</h1><p>{user?'Create a question and share the link with your audience.':'Create a poll, share a link and watch the results arrive live.'}</p><section><h2>{user?'New poll':mode==='signup'?'Create an account':'Welcome back'}</h2><form onSubmit={submit}>{user?<><label>Question<input name="question" required maxLength={180} placeholder="Which workshop should we run next?"/></label>{options.map((v,i)=><label key={i}>Option {i+1}<input required value={v} maxLength={80} onChange={e=>change(options.map((x,j)=>j===i?e.target.value:x))}/></label>)}{options.length<6&&<button className="minor" type="button" onClick={()=>change([...options,''])}>+ Add option</button>}{options.length>2&&<button className="minor" type="button" onClick={()=>change(options.slice(0,-1))}>Remove last option</button>}</>:<><label>Email<input type="email" name="email" autoComplete="email" required/></label><label>Password<input type="password" name="password" autoComplete={mode==='signup'?'new-password':'current-password'} minLength={8} required/></label></>}<button disabled={busy}>{busy?'Saving…':user?'Create poll':mode==='signup'?'Create account':'Sign in'}</button></form>{!user&&<button className="minor" onClick={()=>{setMode(mode==='signup'?'login':'signup');setError('')}}>{mode==='signup'?'Already registered? Sign in':'Create an account'}</button>}<p role="alert">{error}</p></section></>
}
function Ballot({id}){
 const path='polls/'+encodeURIComponent(id);const [poll,setPoll]=useState(null),[counts,setCounts]=useState([]),[choice,setChoice]=useState(-1),[pick,setPick]=useState(-1),[message,msg]=useState(''),[live,setLive]=useState(false),[busy,wait]=useState(false);
 useEffect(()=>{let stream,active=true;api(path).then(data=>{if(!active)return;setPoll(data.poll);setCounts(data.counts);setChoice(data.choice);stream=new EventSource('/api/'+path+'/events');stream.onmessage=e=>{setCounts(JSON.parse(e.data));setLive(true)};stream.onerror=()=>setLive(false)}).catch(e=>msg(e.message));return()=>{active=false;stream?.close()}},[path]);
 async function vote(){wait(true);try{await api(path+'/votes',{choice:pick});setChoice(pick);msg('Vote recorded.')}catch(e){msg(e.message);try{const d=await api(path);setChoice(d.choice);setCounts(d.counts)}catch{}}finally{wait(false)}}
 if(!poll)return <p role="status">{message||'Loading poll…'}</p>;
 const total=counts.reduce((s,n)=>s+n,0);
 return <><h1>{poll.question}</h1><p>{live?'● Live results':'Connecting to live results…'} · {total} {total===1?'vote':'votes'}</p><section><h2>{choice<0?'Cast your vote':'Results'}</h2>{poll.options.map((v,i)=>{const pct=total?Math.round((counts[i]||0)*100/total):0;return <div className="option" key={i}><label>{choice<0&&<input type="radio" name="choice" checked={pick===i} onChange={()=>setPick(i)}/>} {v}{choice===i?' ✓':''}<small>{counts[i]||0} · {pct}%</small></label><div className="track"><i style={{width:pct+'%'}}/></div></div>})}{choice<0&&<button disabled={busy||pick<0} onClick={vote}>Submit vote</button>}<hr/><label>Share this poll<input readOnly value={location.href} onFocus={e=>e.target.select()}/></label><button className="minor" onClick={async()=>{try{await navigator.clipboard.writeText(location.href);msg('Link copied.')}catch{msg('Select and copy the link above.')}}}>Copy link</button><p role="status">{message}</p></section></>
}
function App(){const id=location.pathname.split('/')[2];return <main><header><a href="/">◉ Pollroom</a></header>{id?<Ballot id={id}/>:<Home/>}</main>}
createRoot(document.getElementById('root')).render(<App/>);
