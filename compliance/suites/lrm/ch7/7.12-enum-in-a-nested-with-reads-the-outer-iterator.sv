// lrm: 7.12 6.19
// expect: pass
// The iterator belongs to the whole with expression, which the inner call and
// the enum in it are part of.
module top;
  int w[$];
  initial begin
    w = w.find with (item > w.sum(k) with (k + $bits(enum {A = $bits(item)})));
    w = w.find(j) with (j > w.sum(k) with (k + $bits(enum {B = $bits(j) + $bits(k)})));
  end
endmodule
