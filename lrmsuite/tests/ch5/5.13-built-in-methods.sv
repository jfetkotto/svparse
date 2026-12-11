// lrm: 5.13 6.16 7.5
// expect: pass
// A built-in method is called like a class method, with a dot: string, array
// and enum types have them.
module m;
  string s = "abc";
  int q [$] = '{1, 2};
  int d [];
  typedef enum {X, Y} e_t;
  e_t e = X;
  initial begin
    $display(s.len(), q.size(), d.size(), e.name(), e.next());
    s.toupper();
    q.push_back(3);
    d = new[2];
  end
endmodule
