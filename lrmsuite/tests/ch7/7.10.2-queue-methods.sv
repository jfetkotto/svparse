// lrm: 7.10.2 7.10.2.1 7.10.2.2 7.10.2.3 7.10.2.4 7.10.2.5 7.10.2.6 7.10.2.7
// expect: pass
module m;
  int q [$];
  int n;
  initial begin
    n = q.size();
    q.insert(0, 5);
    q.delete(0);
    q.delete();
    n = q.pop_front();
    n = q.pop_back();
    q.push_front(1);
    q.push_back(2);
  end
endmodule
