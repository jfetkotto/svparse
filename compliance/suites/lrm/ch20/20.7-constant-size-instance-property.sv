// lrm: 20.7 6.23 8.19
// expect: error
// kind: semantic
// error-line: 8
module m;
  class C; bit [3:0] field; endclass
  C obj;
  localparam int A = $size(obj.field);
endmodule
