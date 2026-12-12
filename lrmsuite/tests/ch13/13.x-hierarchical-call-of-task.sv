// lrm: 13.3 13.7
// expect: pass
module sub;
  task t; endtask
  function int f(); return 1; endfunction
endmodule
module m;
  sub u();
  int n;
  initial begin u.t(); n = u.f(); end
endmodule
