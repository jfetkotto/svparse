// lrm: 11.10.1 11.10
// expect: pass
// String literals compare, concatenate and do arithmetic as integral values.
module m;
  if ("ab" + 1 != 16'h6163) $error("arithmetic");
  if (("a" == "a") !== 1 || ("a" == "b") !== 0) $error("compare");
  if ({"a", "b"} !== 16'h6162) $error("concatenation");
endmodule
