
typedef struct packed { bit x; bit y; } S;

checker c1(output bit [1:0] o = '{1, 0});
endchecker

checker c2(output S s = '{x:1, y:0});
endchecker

checker c3(output string s = 5);
endchecker

module m;
    bit [1:0] o;
    S s;
    string str;
    c1 i1(o);
    c2 i2(s);
    c3 i3(str);
endmodule
