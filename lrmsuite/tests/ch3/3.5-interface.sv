// lrm: 3.5
// expect: pass
// An interface bundles signals and is connected as one port.
interface bus; logic req, ack; endinterface
module dev (bus b); assign b.ack = b.req; endmodule
module top; bus b (); dev d (b); endmodule
