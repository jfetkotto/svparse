// lrm: 13.5 13.5.1 13.5.2
// expect: pass
module m;
  function int sum(int a [4]); int s = 0; foreach (a[i]) s += a[i]; return s; endfunction
  function automatic void fill(ref int a [4]); foreach (a[i]) a[i] = i; endfunction
  function int len(string s); return s.len(); endfunction
  function int cnt(int q [$]); return q.size(); endfunction
  int arr [4], q [$], r;
  initial begin
    r = sum(arr);
    fill(arr);
    r = len("abc");
    r = cnt(q);
  end
endmodule
