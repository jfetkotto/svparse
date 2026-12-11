// lrm: D.1 D.2 D.3 D.4 D.5 D.6 D.7 D.8 D.9 D.10 D.11 D.12 D.13 D.14
// expect: pass
module m;
  wire w;
  integer n, s;
  reg [7:0] mem [0:3];
  initial begin
    n = $countdrivers(w, n, n, n, n, n);
    $getpattern(mem[0]);
    $input("file.txt");
    $key;
    $key("k");
    $nokey;
    $list;
    $list(m);
    $log;
    $log("x.log");
    $nolog;
    $reset;
    $reset(0, 0, 0);
    n = $reset_count;
    n = $reset_value;
    $save("chk");
    $restart("chk");
    $incsave("inc");
    $scale(m);
    n = $scale(m);
    $scope(m);
    $showscopes;
    $showscopes(1);
    $showvars;
    $showvars(n);
    $sreadmemb(mem, 0, 3, "0000_0001");
    $sreadmemh(mem, 0, 3, "ff");
  end
endmodule
