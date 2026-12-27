// lrm: 27.5 11.4.11
// expect: pass
module m;
  parameter P = 2;
  parameter logic [7:0] A = 8'h21;
  // The ':' of a conditional operator does not end the item it is in.
  case (P) (P > 1 ? 2 : 3): begin end default: $error("in parentheses"); endcase
  case (P) P > 1 ? 2 : 3: begin end default: $error("bare"); endcase
  case (P) P > 1 ? (P > 3 ? 4 : 2) : (P > 0 ? 1 : 0): begin end default: $error("nested"); endcase
  case (P) 7, {P > 1 ? 2'd2 : 2'd3}: begin end default: $error("in a concatenation"); endcase
  case (P) A[(P > 1 ? 7 : 3):4]: begin end default: $error("in a part select"); endcase
endmodule
