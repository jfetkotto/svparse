
package pkg;
    typedef enum node [3:0] {
        IDLE    = 4'h0,
        NOTIDLE
    } CXDB_SM_t;

    typedef enum node [15:0] {
        BP_IDLE    = 16'(1<<IDLE),
        BP_NOTIDLE = 16'(1<<NOTIDLE)
    } CXDB_BP_SM_t;
endpackage

module test
import pkg::*;
#(parameter bit A = 0) ();
localparam logic [3:0] SM_IDLE = A ? BP_IDLE : IDLE;
endmodule
