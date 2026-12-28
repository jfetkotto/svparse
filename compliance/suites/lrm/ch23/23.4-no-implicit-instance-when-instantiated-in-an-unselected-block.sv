// lrm: 23.4 23.3.1
// expect: pass
// As for a top-level module (LRM 23.3.1), an instantiation in a block that is not
// there is one.
module top;
  module inner;
    $error("inner is instantiated in the text");
  endmodule
  if (0) begin : g
    inner u ();
  end
endmodule
