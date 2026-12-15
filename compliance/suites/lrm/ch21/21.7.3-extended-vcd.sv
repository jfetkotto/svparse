// lrm: 21.7.3 21.7
// expect: pass
// The $dumpports tasks write an extended VCD file of port values.
module m (input a, output b);
  initial begin
    $dumpports(m, "x.evcd");
    $dumpportsoff("x.evcd");
    $dumpportson("x.evcd");
    $dumpportsall("x.evcd");
    $dumpportslimit(100, "x.evcd");
    $dumpportsflush("x.evcd");
  end
endmodule
