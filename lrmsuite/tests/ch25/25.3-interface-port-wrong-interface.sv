// lrm: 25.3
// expect: error
// kind: semantic
interface a; endinterface
interface b; endinterface
module m (a x); endmodule
module top; b y (); m u (y); endmodule
