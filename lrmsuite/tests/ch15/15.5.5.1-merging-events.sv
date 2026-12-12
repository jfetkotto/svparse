// lrm: 15.5.5.1 15.5.5
// expect: pass
// Assigning one event variable to another merges them, so triggering either
// wakes the waiters of both.
module m;
  event a, b;
  int n;
  initial begin
    a = b;
    fork
      begin @b; n = 1; end
      #1 -> a;
    join
    if (n != 1) $error("-> a did not trigger b");
  end
endmodule
