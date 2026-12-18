
`ifdef NOT_DEFINED
    outer
    `ifdef INNER
        inner
    `endif
`else
    kept
`endif
