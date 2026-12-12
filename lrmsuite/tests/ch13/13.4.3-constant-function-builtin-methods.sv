// lrm: 13.4.3
// expect: pass
// A constant function may call any built-in method on its own variables,
// including the ones that change them and so are not constant expressions.
module m;
  function automatic string build();
    string s = "abc", t;
    int q [$];
    s.putc(0, "X");
    t.itoa(42);
    q.push_back(7);
    return {s, t, q.size() == 1 ? "!" : "?"};
  endfunction
  localparam string S = build();
  if (S != "Xbc42!") $error("build gives %s", S);
endmodule
