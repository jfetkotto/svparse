// lrm: 6.20.2 5.7.1
// expect: pass
// A direct unsized fill takes the implied parameter range, even after an override.
module sub #(parameter P = '1, parameter signed S = ('1));
  if ($bits(P) < 32 || P !== '1 || P < 0) $error("unsigned fill");
  if ($bits(S) < 32 || S != -1) $error("signed fill");
endmodule

module top;
  sub a();
  sub #(('1), '1) b();
  localparam X = 'x, Z = ('z), O = '0;
  if ($bits(X) < 32 || X !== 'x || $bits(Z) < 32 || Z !== 'z ||
      $bits(O) < 32 || O !== '0) $error("localparam fill");
  localparam B = 1'b1, E = ~'1;
  if ($bits(B) != 1 || $bits(E) != 1) $error("sized or computed value");
endmodule
