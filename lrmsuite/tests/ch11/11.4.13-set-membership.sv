// lrm: 11.4.13
// expect: pass
module m;
  int a, b, c;
  bit r;
  int arr [3];
  initial begin
    r = a inside {1, 2, 3};
    r = a inside {[1:5]};
    r = a inside {b, c, [10:20]};
    r = a inside {4'b1x0x};
    r = a inside {[b:c]};
    r = a inside {arr};
    r = a inside {[$:5], [10:$]};
    r = !(a inside {1, 2});
  end
endmodule
