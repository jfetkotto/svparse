
typedef logic baz;

import "DPI-C" function void f1(logic[]);
import "DPI-C" function void f2(enum logic {A,B} [] a);
import "DPI-C" function void f3(logic a[]);
import "DPI-C" function void f4(baz [] a[][3][]);
import "DPI-C" function void f5(output baz [] a[][3][]);
import "DPI-C" function void f6(input int a[]);
import "DPI-C" function void f7(inout int a[]);

module m;
    int q[$];
    logic [3:0] a;
    logic b[2][1:-1][4];
    logic [2:0] c[][3][];
    initial begin
        f1(a);
        f2(a);
        f3(b[0][-1]);
        f4(b);
        f4(c);
        f5(b);
        f5(c);
        f6(q);
        f7(q);
    end
endmodule
