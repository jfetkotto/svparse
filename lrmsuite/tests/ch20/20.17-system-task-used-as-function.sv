// lrm: 20.17 20.1
// expect: error
// kind: semantic
// error-line: 9
// $display is a system task: it gives no value, so it cannot be the right side
// of an assignment. (A name no built-in defines may be a PLI task, 36.3.)
module m;
  int n;
  initial n = $display("x");
endmodule
