# Lema de Hensel

## Elevando uma Raiz

O lema de Hensel eleva uma solução de uma congruência polinomial módulo um primo a uma solução módulo potências mais altas desse primo. A derivada na raiz conhecida controla a elevação. Quando a derivada é não nula módulo o primo, a elevação é única em cada etapa e a raiz sobrevive a todas as potências.

## O Passo de Correção

O passo de correção é uma congruência linear. Se \(r\) resolve \(f(x) \equiv 0 \pmod{p}\), escreva a raiz elevada como \(r + p t\). Expandindo \(f\) e dividindo por \(p\), obtém-se uma congruência para \(t\) módulo \(p\), e o coeficiente é a derivada \(f'(r)\). Resolver essa congruência linear produz o próximo dígito da raiz elevada.

## Quando a Elevação Falha

A elevação pode falhar quando a derivada se anula módulo o primo. Uma raiz repetida pode se dividir, persistir ou desaparecer à medida que o módulo cresce, e a fórmula simples de correção deixa de determinar uma elevação única. Reconhecer esse caso é importante em algoritmos que resolvem congruências polinomiais e na fatoração de polinômios sobre os números \(p\)-ádicos.
