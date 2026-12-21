// lrm: 23.8
// expect: pass
// o.t and o.f name a task and a function of the instance o of top, found
// upward from child as scope_name.item_name (LRM 23.8 step b).
module other;
  task automatic t(input int a); endtask
  function automatic int f(); return 1; endfunction
endmodule
module child;
  int n;
  initial begin
    o.t(1);
    n = o.f();
  end
endmodule
module top;
  other o ();
  child c ();
endmodule
