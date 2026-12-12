// lrm: 9.3.4
// expect: pass
// A named block can be disabled and its variables named hierarchically.
module m;
  initial begin : blk
    int v;
    v = 1;
    $display(blk.v);
  end
  initial begin
    disable blk;
  end
endmodule
