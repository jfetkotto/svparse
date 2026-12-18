// lrm: 6.22.2
// expect: pass
// Unpacked fixed-size arrays are equivalent if their elements are and their
// sizes are equal, whatever the bounds.
module m;
  bit [9:0] A [0:5];
  bit [1:10] B [6];
  typedef bit [10:1] uint10;
  uint10 C [6:1];
  initial begin
    A = B;
    B = C;
    C = A;
  end
endmodule
