// lrm: 21.2.2 21.2.3
// expect: pass
module m;
  int i;
  initial begin
    $strobe("%d", i);
    $strobeb(i);
    $strobeo(i);
    $strobeh(i);
    $monitor("%d", i);
    $monitorb(i);
    $monitoro(i);
    $monitorh(i);
    $monitoron;
    $monitoroff;
  end
endmodule
