// lrm: 6.16 6.22.4
// expect: error
// kind: semantic
// error-line: 9
module m;
  bit [15:0] r;
  initial begin
    // The result "shall be of string type" (Table 6-9), of literals too.
    r = {0{"ab"}};
  end
endmodule
