// lrm: 13.5
// expect: error
// kind: semantic
// error-line: 9
// A nonvoid function call may be an operand; v is a variable, not a function.
module m;
  int v, x;
  initial begin
    x = v(1) + 1;
  end
endmodule
