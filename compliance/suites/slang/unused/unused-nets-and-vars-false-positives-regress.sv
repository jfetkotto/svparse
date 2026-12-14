
interface I(input clk);
    logic baz;
    modport m(input clk, baz);
    modport n(output baz);
endinterface

module i_reader(I.m intf, output logic obs);
    assign obs = intf.clk & intf.baz;
endmodule

module i_writer(I.n intf);
    assign intf.baz = 1'b0;
endmodule

module m(output v);
    wire clk = 1;
    I i(clk);
    logic rd_obs;
    i_reader ir(i, rd_obs);
    i_writer iw(i);
    initial $display(rd_obs);

    int x,z;
    if (0) begin : blk1
        assign x = 1;
        always_ff @(posedge clk) v <= x;

        assign z = 1;
    end
    else begin : blk2
        assign z = 1;
    end

    wire integer y = z;
    initial $dumpvars(m.y);

    event e[4];
    initial begin
       for (int i = 0; i < 4; i++) begin
           ->e[i];
       end
       @ e[0] begin end
    end

    initial begin
        int b[$];
        static int q = 1;
        string s1;
        s1.itoa(q);
        b.push_back(1);
    end
endmodule

(* unused *) module n #(parameter int i)(input x, output y, output z);
    logic [i-1:0] a = 1;
    assign y = a[x];
endmodule

package p;
    (* unused *) int i;
endpackage

module q(
    output logic [7:0] lhs,
    input  logic [7:0] rhs,
    input  logic [2:0] lhs_lsb,
    input  logic [2:0] rhs_lsb
);
   always_comb begin
       lhs = 0;
       lhs[lhs_lsb +: 2] = rhs[rhs_lsb +: 2];
   end

   wire w, x;
   tranif1(w, x, 1'b1);
endmodule

class C;
    extern function int foo(int a);
    virtual function bar(int b);
        int c[$];
        c.push_back(1);
        return 0;
    endfunction
endclass

function int C::foo(int a);
    return a;
endfunction

(*unused*) import "DPI-C" function void dpi_func(int i);

class D;
    (*maybe_unused*) int s1[$];
    (*maybe_unused*) int s2[int];
    function void f();
        int i = 0;
        foreach (s2[j]) begin
            int k = j * 4;
            s1[i++] = k;
        end
    endfunction
endclass

module s;
    C c = new;
    D d = new;
    initial begin
        void'(c.bar(0));
        void'(c.foo(0));
        d.f();
    end
endmodule
