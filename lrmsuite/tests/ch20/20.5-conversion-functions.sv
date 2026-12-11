// lrm: 20.5
// expect: pass
module m;
  integer i;
  real r;
  logic [63:0] b;
  logic [31:0] sb;
  shortreal sr;
  initial begin
    i = $rtoi(3.7);
    r = $itor(3);
    b = $realtobits(1.5);
    r = $bitstoreal(b);
    sb = $shortrealtobits(1.5);
    sr = $bitstoshortreal(sb);
    i = $signed(5);
    i = $unsigned(-1);
    i = $cast(i, 5);
  end
endmodule
