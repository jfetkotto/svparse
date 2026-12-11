// lrm: G.6
// expect: pass
module m;
  process p;
  process::state st;
  initial begin
    st = p.status();
    if (st == process::FINISHED || st == process::RUNNING || st == process::WAITING
        || st == process::SUSPENDED || st == process::KILLED) ;
  end
endmodule
