
package p1;
    import "DPI-C" function void f(input bit [] a);
endpackage

package p2;
    import "DPI-C" function void f(input bit a[]);
endpackage

module top;
    bit arr[2];
    initial begin
        p1::f(1);
        p2::f(arr);
    end
endmodule
