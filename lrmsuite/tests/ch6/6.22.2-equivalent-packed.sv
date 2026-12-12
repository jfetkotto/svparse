// lrm: 6.22.2
// expect: pass
// Packed types with the same bit count, state count and sign are equivalent
// without matching.
module m;
  typedef bit signed [7:0] BYTE;
  typedef struct packed signed {bit[3:0] a, b;} uint8;
  BYTE x;
  byte y;
  uint8 z;
  initial begin
    x = y;
    y = z;
    z = x;
  end
endmodule
