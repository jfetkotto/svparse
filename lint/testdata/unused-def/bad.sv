// lint-top: top
module never (); endmodule             // want
interface ifc; endinterface            // want
module leaf (); endmodule
module gated (); endmodule
module top;
  leaf u ();
  if (0) begin : g gated u2 (); end    // an instance not elaborated counts
endmodule
