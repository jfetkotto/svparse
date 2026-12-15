
class Q; int a; endclass
class R;
    int h;
    Q q;
endclass
class P;
    int h;
    int aa[int];
endclass

module m;
    R r = new;
    P p = new;
    longint x;
    initial begin
        {>>{r}} = 64'h1;
        x = {>>{r}};
        {>>{p}} = 64'h1;
        r = R'(64'h1);
    end
endmodule
