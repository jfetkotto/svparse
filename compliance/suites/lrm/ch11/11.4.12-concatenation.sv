// lrm: 11.4.12 11.4.12.1
// expect: pass
module m;
  localparam logic [3:0] A = 4'hA;
  localparam logic [7:0] B = {A, 4'h5};
  localparam logic [11:0] C = {A, A, A};
  localparam logic [7:0] D = {2{A}};
  localparam logic [9:0] E = {2'b11, {2{A}}};
  localparam logic [3:0] F = {{0{A}}, A};
  if (B !== 8'hA5 || C !== 12'hAAA || D !== 8'hAA || E !== 10'h3AA) $error("concatenation");
endmodule
