// lrm: 35.7 35.8
// expect: pass
module m;
  function int f(int a); return a; endfunction
  task t(); endtask
  export "DPI-C" function f;
  export "DPI-C" c_t = task t;
endmodule
