// lrm: A.6.9
// expect: pass
// Task calls, function calls as statements, and void casts.
module m;
  task t(int x); endtask
  function int f(); return 0; endfunction
  initial begin
    t(1);
    void'(f());
    f();
  end
endmodule
