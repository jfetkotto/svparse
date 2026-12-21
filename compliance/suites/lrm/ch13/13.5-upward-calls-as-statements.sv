// lrm: 13.5 23.8.1
// expect: pass
// Tasks and void functions found above the instance (LRM 23.8, 23.8.1) are
// called as statements, a nonvoid function's value is discarded through a
// void cast, the arguments fit their formals, and a function may start a task
// in a fork ... join_none (LRM 13.4.4).
module other;
  task automatic ot(input int a); endtask
  function void ovf(int a); endfunction
endmodule
module child;
  int n;
  string s = "x";
  function automatic void g(); fork t(1); join_none endfunction
  initial begin
    t(n);
    vf(2);
    void'(f(s));
    n = f("y");
    o.ot(n);
    o.ovf(3);
    g();
  end
endmodule
module top;
  task automatic t(input int a); endtask
  function void vf(int a); endfunction
  function automatic int f(string a); return a.len(); endfunction
  other o ();
  child c ();
endmodule
