// lrm: 23.3.3.4 6.10
// expect: error
// kind: semantic
// error-line: 8
// "s" is not declared previously where s is connected, so it is no interface
// instance there.
interface bus (bus p); endinterface
module top; bus s (s); endmodule
