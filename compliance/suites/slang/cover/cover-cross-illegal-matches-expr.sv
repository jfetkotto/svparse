
module m;
    logic [0:7] a, b;
    parameter [0:7] mask = 127;

    covergroup cg;
        coverpoint a {
            bins low[] = {[0:127]};
            bins high = {[128:255]};
        }

        coverpoint b {
            bins two[] = b with (item % 2 == 0);
            bins three[] = b with (item % 3 == 0);
        }

        X: cross a,b {
            bins apple = X matches 127;
        }
    endgroup
endmodule
