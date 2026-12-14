// lrm: 33.4.1.2
// expect: error
// kind: semantic
// error-line: 6
module top; endmodule
config c; design top; default liblist a; default liblist b; endconfig
