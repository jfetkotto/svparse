// lrm: 25.3
// expect: error
// kind: semantic
// error-line: 7 8
interface a; endinterface
interface b; endinterface
module m (a x); endmodule
module top; b y (); m u (y); endmodule
