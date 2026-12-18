// lrm: 13.5.5
// expect: pass
module m;
  function int f(); return 1; endfunction
  task t; endtask
  int n;
  initial begin n = f(); t; t(); end
endmodule
