
package p;
    function automatic int spin(int n);
        int s = 0;
        for (int i = 0; i < n; i++) s++;
        return s;
    endfunction
endpackage

module leaf;
    localparam int A = p::spin(2000);
    localparam int B = p::spin(2000) + p::spin(2000) + p::spin(2000) + p::spin(2000) +
                       p::spin(2000);
endmodule

module top;
    leaf l1();
    leaf #() l2();
endmodule
