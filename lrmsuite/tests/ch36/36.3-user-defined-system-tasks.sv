// lrm: 36.3 36.3.1 36.3.2 36.4 36.5
// expect: pass
// A $name that no built-in defines can be registered by a PLI application, so
// the parser must accept the call.
module m;
  int n;
  initial begin
    $my_task;
    $my_task();
    $my_task(1, 2, "x");
    n = $my_func(3);
    n = $my_func(n) + 1;
    $my$task$with$dollars(1);
  end
endmodule
