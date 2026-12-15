// lrm: 23.3.1 23.3
// expect: pass
// An uninstantiated module is a top-level module, reached from $root.
module top;
  int n = 3;
  initial if ($root.top.n != 3) $error("$root.top.n");
endmodule
