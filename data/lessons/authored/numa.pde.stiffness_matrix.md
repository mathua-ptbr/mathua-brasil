# A matriz de rigidez

A matriz de rigidez contém as integrais das derivadas das funções de base. Ela é simétrica positiva semidefinida e, junto com uma matriz de massa, forma o operador discreto.

## Entradas

A entrada \((i,j)\) é \(\int\nabla\phi_i\cdot\nabla\phi_j\). Funções de base vizinhas se sobrepõem, então a entrada é não nula apenas para nós adjacentes.

## Custo de montagem

Cada elemento contribui com um pequeno bloco denso. O custo total de montagem é proporcional ao número de elementos vezes o quadrado do tamanho da base local.

## Condicionamento

O número de condição cresce como \(h^{-2}\) à medida que a malha é refinada. Pré-condicionamento ou um solucionador multinível é necessário para malhas grandes.

Para verificar seu entendimento, integre os gradientes, conte os blocos de elementos e refine a malha.

A matriz de rigidez é a forma derivada da mesma malha que carrega a massa.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
