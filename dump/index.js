import { SMTPServer } from 'smtp-server';

const server = new SMTPServer({
    allowInsecureAuth: true,
    authOptional: true,
    onConnect(session, cb){
        console.log("on connect", session.id);
        cb(); // accept the connection
    },
    onMailFrom(address, session, cb){
        console.log("onMailFrom", address.address, session.id);
        cb();
    },
    onRcptTo(address, session, cb){
        console.log("onRcptTo", address.address, session.id);
        cb();
    },
    onData(stream, session, cb){
        stream.on("data", (data)=>{
            console.log("onData ", data.toString())
        })
        stream.on("end",cb)
    }
});

server.listen(25, ()=> console.log("server running on port: 25"))