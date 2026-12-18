// lrm: 12.7.1
// expect: pass
module m;
  initial for (enum {A, B} f = A; f != B; f = B) begin automatic int i = B; end
  initial for (struct packed {bit a; bit b;} s = 2'b01, t = 2'b10; s != t; s = t) begin end
  initial for (var enum {C, D} g = C; g != D; g = D) begin end
endmodule
