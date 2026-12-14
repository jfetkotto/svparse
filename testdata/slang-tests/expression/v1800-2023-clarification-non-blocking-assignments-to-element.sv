
module m;
    int i[];
    struct { logic foo[]; } s;
    int fa[2][];
    int fq[2][$];
    int fb[2][2];
    initial begin
        i[0] <= 1;
        s.foo[0] <= 1;
        fa[0][1] <= 1;
        fq[0][1] <= 1;
        fb[0][1] <= 1;
    end
endmodule
