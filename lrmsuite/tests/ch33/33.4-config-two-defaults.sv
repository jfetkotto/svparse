// lrm: 33.4.1.2
// expect: error
// kind: semantic
module top; endmodule
config c; design top; default liblist a; default liblist b; endconfig
