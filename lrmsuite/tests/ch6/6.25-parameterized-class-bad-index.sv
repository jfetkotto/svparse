// lrm: 6.25 8.25
// expect: error
// kind: semantic
// The specialization has 8 elements, so index 8 is out of range.
module m;
  class Box #(int N = 4);
    int data [N];
  endclass
  typedef Box #(8) b8_t;
  b8_t c;
  initial begin
    c = new;
    c.data[8] = 1;
  end
endmodule
