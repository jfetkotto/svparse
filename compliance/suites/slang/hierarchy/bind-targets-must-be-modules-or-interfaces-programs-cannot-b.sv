
program p(input logic a); endprogram
program pg; endprogram
checker ck(logic a); endchecker
interface tif; logic a = 0; endinterface
interface other; endinterface

module top;
    tif t1();
    pg pi();
endmodule

bind tif p bp1(a);
bind top.t1 p bp2(a);
bind tif: top.t1 p bp3(a);
bind pg ck c1(1'b0);

bind tif ck bc(a);
bind tif other o();
bind top p bp4(1'b0);
