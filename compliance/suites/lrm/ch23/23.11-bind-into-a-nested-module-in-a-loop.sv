// lrm: 23.11 27.4
// expect: error
// kind: semantic
// error-line: 10
module chk; endmodule
module top;
  module k; endmodule
  k z();
  for (genvar g = 0; g < 2; g++) begin
    bind k chk c();
  end
endmodule
