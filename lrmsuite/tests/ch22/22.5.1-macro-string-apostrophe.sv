// lrm: 22.5.1 5.7.1
// expect: pass
// An apostrophe in a stringized macro text is text, not the start of a
// number, and formal arguments around it are still substituted.
module m;
`define P(M) `"it's M, 4's, a 's', 4'M, M's`"
  localparam string S = `P(go);
  if (S != "it's go, 4's, a 's', 4'go, go's") begin : b
    $error("wrong expansion: %s", S);
  end
endmodule
