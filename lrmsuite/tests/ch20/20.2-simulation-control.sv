// lrm: 20.2
// expect: pass
module m;
  initial begin
    $finish;
    $finish(0);
    $finish(1);
    $finish(2);
    $stop;
    $stop(1);
    $exit;
  end
endmodule
