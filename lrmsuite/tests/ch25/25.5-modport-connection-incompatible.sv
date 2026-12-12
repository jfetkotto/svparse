// lrm: 25.5.2
// expect: error
// kind: semantic
// error-line: 7
interface bus; logic req; modport a (input req); modport b (output req); endinterface
module m (bus.a x); endmodule
module top; bus i (); m u (i.b); endmodule
