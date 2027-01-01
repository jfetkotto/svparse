// lrm: 11.4.11 11.8.2
// expect: pass
module top;
  if (((1'bx ? 1'sb1 : 4'sb0001) == 4'b0001) !== 1'b1)
    $error("unsigned comparison");
  if ((1'bz ? 0 : 1'sb1) !== 32'b0000000000000000000000000000000x)
    $error("only the low bit differs");

  // The assignment gives the width, but both branches are still signed.
  localparam logic [7:0] assigned = 1'bx ? 1'sb1 : 4'sb0001;
  if (assigned !== 8'bxxxxxxx1) $error("signed branches");

  case (1'bx ? 1'sb1 : 4'sb0001)
    4'sb0001: begin : selected end
    8'hff: $error("wrong match");
    default: $error("missed match");
  endcase

  function automatic int chosen(input logic sel);
    case (sel ? 1'sb1 : 4'sb0001)
      8'h01: return 1;
      default: return 0;
    endcase
  endfunction
  if (chosen(1'bz) != 1) $error("constant function");
  if (((1'bz ? 1'sb1 : 4'sb0001) inside {4'sb0010, 8'h01}) !== 1'b1)
    $error("inside");
endmodule
