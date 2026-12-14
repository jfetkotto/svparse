
task automatic t1(ref int r, ref static int rs);
    fork
        automatic int k = r;
        begin
            automatic int m = r;
            automatic int n = rs;
            #1 $display(k, m, n);
        end
    join_none
    fork
        begin
            automatic int m = r;
            $display(m);
        end
    join_any
    fork
        begin
            automatic int m = r;
            $display(m);
        end
    join
endtask
