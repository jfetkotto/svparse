
module test();
  timeunit 1ns/1ps;

    if (1.0 == 1ns)
      $info("TEST1 PASSED");
    else
      $info("TEST1 FAILED");

    if (1fs == 10fs)
      $info("TEST2 PASSED");
    else
      $info("TEST2 FAILED");

    if (1fs == 0.000001)
      $info("TEST3 FAILED (SCALED/!ROUNDED)");
    else
      if (1fs == 0.000000000000001)
        $info("TEST3 FAILED (!SCALED/!ROUNDED)");
      else
        if (1fs == 0.0)
          $info("TEST3 PASSED");
        else
          $info("TEST3 REALLY FAILED");
endmodule : test
