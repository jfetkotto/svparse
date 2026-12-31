// lrm: 6.25 8.25
// expect: pass
// The specialization has 8 elements. (A constant index past the end is not
// illegal: the LRM makes a read give x and a write do nothing, 7.4.6.)
module m;
  class Box #(int N = 4);
    int data [N];
  endclass
  typedef Box #(8) b8_t;
  b8_t c;
  initial c = new;
  // $bits of a fixed-size property uses only its type (20.6.2).
  // Constant $size would refer to a dynamic object's element (20.7, 6.23).
  if ($bits(c.data) != 8 * 32) $error("specialization size");
endmodule
