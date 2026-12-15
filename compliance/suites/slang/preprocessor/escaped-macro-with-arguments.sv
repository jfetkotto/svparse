
`define \quote (x)  `"`\`"x`\`"`"
module m;
  initial begin
    $display(`quote(text));
    $display(`\quote (text));
  end
endmodule
