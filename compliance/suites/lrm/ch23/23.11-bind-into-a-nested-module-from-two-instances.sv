// lrm: 23.11
// expect: error
// kind: semantic
// error-line: 10
module chk; endmodule
module top;
  module k; endmodule
  k z();
  module i;
    bind k chk c();
  endmodule
  i x(), y();
endmodule
