// lrm: 27.5 12.5
// expect: pass
module m;
  case (4'hf + 4'h1) 5'd16: begin end default: $error("a wider item"); endcase
  case (5'd16) 4'hf + 4'h1: begin end default: $error("an item that carries"); endcase
  case (4'hf + 4'h1) 4'h0: $error("the carry is lost"); 8'd16: begin end default: $error("a later item"); endcase
  case (4'hf + 4'h1) 4'h0: begin end default: $error("no longer item"); endcase
  case (4'shf) 8'shff: begin end default: $error("all signed"); endcase
  case (4'shf) 8'shff: $error("extended with its sign"); 8'h01: $error("no match"); default: begin end endcase
  case (4'hf) '1: begin end default: $error("an item that fills"); endcase
endmodule
