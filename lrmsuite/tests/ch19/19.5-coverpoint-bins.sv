// lrm: 19.5 19.5.1 19.5.1.1 19.5.1.2
// expect: pass
module m (input logic [7:0] v, input int i);
  covergroup cg;
    coverpoint v {
      bins low = {[0:63]};
      bins mid[] = {[64:127]};
      bins hi[4] = {[128:255]};
      bins one = {1};
      bins some = {1, 3, 5, [7:9]};
      bins other = default;
      bins vals[] = {1, 2, 3};
      bins unb = {[200:$]};
      bins expr = {[0:i]};
      bins withb[] = v with (item % 2 == 0);
      bins sets[] = {[0:3]} with (item > 1);
    }
  endgroup
endmodule
