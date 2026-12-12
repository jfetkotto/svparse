// lrm: 23.5
// expect: error
// kind: semantic
// error-line: 5 6
extern module m (input a, output b);
module m (input a); endmodule
