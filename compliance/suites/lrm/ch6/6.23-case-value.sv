// lrm: 6.23
// expect: error
// kind: semantic
// error-line: 8
module top;
  case (type(int))
    type(int): begin : first wire x; end
    1: begin : second wire y; end
  endcase
endmodule
