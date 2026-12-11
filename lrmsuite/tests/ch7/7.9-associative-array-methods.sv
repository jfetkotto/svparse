// lrm: 7.9 7.9.1 7.9.2 7.9.3 7.9.4 7.9.5 7.9.6 7.9.7
// expect: pass
module m;
  int a [string];
  string k;
  int n;
  initial begin
    n = a.num();
    n = a.size();
    a.delete("x");
    a.delete();
    n = a.exists("x");
    n = a.first(k);
    n = a.last(k);
    n = a.next(k);
    n = a.prev(k);
  end
endmodule
