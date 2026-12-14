
class uvm_domain;
  uvm_domain m_domains[string];
  function uvm_domain get_common_domain();
    uvm_domain domain;
    return m_domains[domain];
  endfunction
endclass
