// lrm: 12.5.4 11.4.13 11.8.2
// expect: pass
module m;
  // a is extended with zeros where the item is unsigned.
  function automatic int f(logic signed [3:0] a, logic signed [7:0] b);
    case (a | b) inside
      8'hff: return 1;
      8'h0f: return 2;
      default: return 3;
    endcase
  endfunction
  if (f(4'sb1111, 8'sh00) != 2) $error("case inside");
endmodule
