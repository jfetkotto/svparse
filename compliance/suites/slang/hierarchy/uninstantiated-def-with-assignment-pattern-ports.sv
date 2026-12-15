
module sub(
  input logic [31:0] data [3:0]
);
endmodule

module unused;
  sub u0(.data('{default:'0}));
endmodule

module top;
endmodule
