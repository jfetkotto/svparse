// lrm: 12.5 11.8.2
// expect: pass
module m;
  // Unsized items let the sum carry; a two-bit item keeps the sum at two bits.
  function automatic int wide(input logic [1:0] a, b);
    case (a + b)
      0, 1, 2, 3: return 0;
      default: return 1;
    endcase
  endfunction
  function automatic int narrow(input logic [1:0] a, b);
    case (a + b)
      2'd0, 2'd1, 2'd2, 2'd3: return 0;
      default: return 1;
    endcase
  endfunction
  if (wide(3, 3) != 1 || narrow(3, 3) != 0) $error("case selector carry");
endmodule
