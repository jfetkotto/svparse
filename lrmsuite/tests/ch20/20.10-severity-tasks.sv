// lrm: 20.10 20.10.1
// expect: pass
module m;
  parameter int P = 1;
  initial begin
    $fatal;
    $fatal(1);
    $fatal(0, "msg %0d", 1);
    $error;
    $error("e");
    $error("e %0d", 1);
    $warning("w");
    $info("i");
    $info;
  end
  if (P < 0) $fatal(1, "bad");
  if (P < 0) $error("bad");
  if (P < 0) $warning("w");
  if (P < 0) $info("i");
endmodule
