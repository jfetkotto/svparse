
package models;
    class Monitor;
        virtual interface plain_if plain;
        virtual data_if #(.WIDTH(settings::Width)).sink data;
        typedef virtual alias_if alias_t;
        function void set_port(virtual arg_if port); endfunction
        typedef holder#(virtual nested_if)::value_t scoped_t;
        typedef outer_pkg::holder#(inner_pkg::type_t)::value_t another_t;
    endclass
endpackage
