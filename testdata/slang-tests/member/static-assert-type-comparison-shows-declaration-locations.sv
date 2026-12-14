
package pkg;
    typedef struct packed { logic [7:0] x; } foo_t;
    typedef struct packed { logic [7:0] x; } bar_t;
endpackage

interface I_inner #(parameter type T_inner = logic);
    import pkg::*;
    $static_assert(type(T_inner) == type(foo_t));
endinterface

interface I_outer #(parameter type T_outer = logic);
    I_inner #(.T_inner(T_outer)) inner_inst();
endinterface

module top;
    import pkg::*;
    I_outer #(.T_outer(bar_t)) outer_inst();
endmodule
