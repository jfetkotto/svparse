// lrm: 25.5
// expect: pass
// The members a modport lists are reachable through it in their directions.
interface bus; logic req, ack; modport master (output req, input ack); endinterface
module m (bus.master b);
  logic seen;
  initial begin
    b.req = 1;
    seen = b.ack;
  end
endmodule
module top;
  bus i ();
  m u (.b(i));
endmodule
