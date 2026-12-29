// lrm: 10.4 23.4
// expect: error
// kind: semantic
// error-line: 11
module top;
  module a;
    module b;
      int x;
    endmodule
  endmodule
  initial a.b = 2;
endmodule
