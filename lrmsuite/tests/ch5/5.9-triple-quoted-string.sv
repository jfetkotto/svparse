// lrm: 5.9
// expect: pass
// A triple-quoted string may hold newlines and quotes.
module m;
  localparam string s = """line one
line "two"
""";
  if (s == "") $error("empty");
endmodule
