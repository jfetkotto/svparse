
module t;
    task task1;
    endtask

    import "DPI-C" context task dpi_init;

    initial begin
        dpi_init;
        task1;
    end
endmodule
