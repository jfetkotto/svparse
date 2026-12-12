// lrm: 15.5.2 15.5
// expect: pass
// @ on a named event blocks until the event is triggered.
module m;
  event e;
  int n;
  initial begin
    fork
      begin @e; n = 1; end
      #1 -> e;
    join
    if (n != 1) $error("the waiter did not wake");
  end
endmodule
