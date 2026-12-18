// lrm: 21.7.1 21.7
// expect: pass
// The 4-state VCD tasks choose a file and variables and switch dumping.
module m;
  logic a;
  initial begin
    $dumpfile("x.vcd");
    $dumpvars(0, m);
    $dumpoff;
    $dumpon;
    $dumpall;
    $dumplimit(1000);
    $dumpflush;
  end
endmodule
