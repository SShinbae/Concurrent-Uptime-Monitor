import os,pty,time,json,subprocess,select,signal,tempfile,sys,re
proj="/Users/Ahnaf/Side Project/Go/go-project"
s8000=subprocess.Popen(["python3","-m","http.server","8000","--bind","127.0.0.1","--directory",tempfile.mkdtemp()],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
time.sleep(1)
subprocess.run(["go","build","-o","/dev/null","."],cwd=proj)  # warm cache
pid,fd=pty.fork()
if pid==0:
    os.chdir(proj); os.execvp("go",["go","run",".","-interval","2s","-timeout","1s","http://127.0.0.1:8000","http://127.0.0.1:8001"])
t0=time.time(); ev=[]; buf=b""; s8001=None; stage=0; t_up=None
def pump(dur):
    end=time.time()+dur
    while time.time()<end:
        r,_,_=select.select([fd],[],[],0.02)
        if r:
            try: d=os.read(fd,4096)
            except OSError: return False
            if not d: return False
            ev.append([round(time.time()-t0,3),d.decode(errors="replace")])
    return True
def text(): return "".join(e[1] for e in ev)
alive=True
while alive and time.time()-t0<30:
    alive=pump(0.1)
    txt=text()
    if stage==0 and len(re.findall(r"127.0.0.1:8001 .*\b0/2\b",txt))>=1 and txt.count("UP")>=2:
        s8001=subprocess.Popen(["python3","-m","http.server","8001","--bind","127.0.0.1","--directory",tempfile.mkdtemp()],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL); stage=1
    if stage==1 and re.search(r"UP\s+http://127.0.0.1:8001",txt):
        t_up=time.time(); stage=2
    if stage==2 and time.time()-t_up>1.2:
        os.write(fd,b"\x03"); stage=3; pump(2.5); break
for p in (s8000,s8001):
    if p: p.terminate()
json.dump(ev,open(sys.argv[1],"w")); print(text()); print("end t",ev[-1][0])
