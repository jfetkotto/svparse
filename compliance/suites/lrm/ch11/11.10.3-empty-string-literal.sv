// lrm: 11.10.3 11.10
// expect: pass
// "" is equivalent to "\0", the value 0, which differs from "0".
module m;
  if ("" !== 8'h00) $error("empty string literal is not one NUL byte");
  if ("" == "0") $error("empty string equals \"0\"");
endmodule
