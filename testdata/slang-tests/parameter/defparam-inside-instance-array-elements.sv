
module leaf #(parameter W = 1);
  if (W != 8) $error("Unexpected value for W: %0d", W);
endmodule

module mid;
  leaf l ();
  defparam l.W = 8;
endmodule

module top;
  mid m [1:0] ();
  mid n [1:0][2:0] ();
  mid s ();
endmodule
