
typedef string baz;

import "DPI-C" function void f1(baz[] a);
import "DPI-C" function void f2(bit[][1:3]);
import "DPI-C" function void f3(bit[3:0][]);
import "DPI-C" function void f4(bit[] a [][2][]);
import "DPI-C" function void f5(event a [][2][]);

module m;
    string a;
    int b[1][2][3];
    bit c[4][5][6];
    bit d[4];
    initial begin
        f4(a);
        f4(b);
        f4(c);
        f4(d);
    end
endmodule
