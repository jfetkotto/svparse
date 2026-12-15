
package subroutines;
    task automatic put_data (input value, ref d[$]);
        d.push_back(value);
    endtask
endpackage

module stack (input clk, input int data);
    import subroutines::*;
    int data_q[$];
    always @(posedge clk)
        put_data(data[0], data_q);
endmodule
