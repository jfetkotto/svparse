// lrm: 6.19.3
// expect: error
// kind: semantic
// error-line: 7
module top;
  typedef enum bit [3:0] {A = 10, B = 9} E;
  localparam E C = 1'bx ? A : 4'b1001;
endmodule
