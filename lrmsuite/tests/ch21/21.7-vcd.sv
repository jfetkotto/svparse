// lrm: 21.7 21.7.1 21.7.3
// expect: pass
module m;
  logic a;
  initial begin
    $dumpfile("x.vcd");
    $dumpvars;
    $dumpvars(0);
    $dumpvars(1, m);
    $dumpvars(0, m.a, m);
    $dumpoff;
    $dumpon;
    $dumpall;
    $dumplimit(1000);
    $dumpflush;
    $dumpports;
    $dumpports(m, "x.evcd");
    $dumpportsoff("x.evcd");
    $dumpportson("x.evcd");
    $dumpportsall("x.evcd");
    $dumpportslimit(100, "x.evcd");
    $dumpportsflush("x.evcd");
  end
endmodule
