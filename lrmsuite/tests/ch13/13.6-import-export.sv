// lrm: 13.6 35.2 35.3
// expect: pass
module m;
  import "DPI-C" function int c_add(int a, int b);
  import "DPI-C" context task c_wait(input int n);
  import "DPI-C" pure function real c_sqrt(real x);
  import "DPI-C" function void c_void();
  import "DPI-C" c_alias = function int c_other(int a);
  export "DPI-C" function sv_fn;
  export "DPI-C" task_alias = task sv_task;
  function int sv_fn(int a); return a; endfunction
  task sv_task; endtask
  int n;
  initial n = c_add(1, 2);
endmodule
