// lrm: 23.6 23.4
// expect: error
// kind: semantic
// error-line: 11
module top;
  module inner;
    int x;
  endmodule
  initial begin
    inner.x = 1;
    inner.y = 1;
  end
endmodule
