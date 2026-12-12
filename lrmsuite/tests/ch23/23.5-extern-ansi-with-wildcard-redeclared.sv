// lrm: 23.5 23.2.2.2
// expect: error
// kind: semantic
// error-line: 8
// (.*) places the ANSI ports of the extern declaration on the module, so the
// body cannot declare them again.
extern module m (input a);
module m (.*); input a; endmodule
