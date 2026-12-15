
logic a, b, c;
int d;

sequence sub_seq(lv);
int lv;
(a ##1 !a, lv = 1) ##1 !b[*0:$] ##1 b && (1 == lv);
endsequence

sequence seq;
int v1;
c ##1 sub_seq(v1)
##1 (d == v1);
endsequence

module m;
    int m;
    assert property(seq);
endmodule
