// lrm: 20.11
// expect: pass
module m;
  initial begin
    $assertoff;
    $asserton;
    $assertkill;
    $assertoff(0);
    $assertoff(0, m);
    $assertcontrol(1);
    $assertcontrol(3, 15);
    $assertpasson;
    $assertpassoff;
    $assertfailon;
    $assertfailoff;
    $assertnonvacuouson;
    $assertvacuousoff;
  end
endmodule
