// lrm: 6.16 6.22.4 11.4.12.2
// expect: error
// kind: semantic
// error-line: 11
module m;
  int i = 2;
  bit [15:0] r;
  initial begin
    // The multiplier is not constant, so this is a string, which needs a cast
    // to become a vector ("invalid" in the example of LRM 6.16).
    r = {i{"Hi"}};
  end
endmodule
