
module top;
    logic clk = 0;
    int dyn[] = '{0};
    int sv;
    initial begin : blk
        fork : fj
            begin : fb
                static int fv;
            end
        join
    end

    checker chk;
        int local_dyn[];
        a1: assert property (@(posedge clk) dyn[0] == 0);
        a2: assert #0 (dyn[0] == 0);
        a3: assert property (@(posedge clk) blk.fj.fb.fv == 0);
        a4: assert property (@(posedge clk) sv == 0);
        a5: assert property (@(posedge clk) local_dyn[0] == 0);

        always_comb begin
            a6: assert final (dyn[0] == 0);
            a7: assert (sv == 0);
        end
    endchecker

    chk i();
endmodule
