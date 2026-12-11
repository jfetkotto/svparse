// lrm: 13.7
// expect: pass
module m;
  function int f(); return 1; endfunction
  int f_n;
  task t; endtask
  initial begin
    f_n = f();
    m.t();
    m.f_n = m.f();
  end
endmodule
