# Amostragem por importância para integrais

A amostragem por importância sorteia de uma distribuição proposta e repondera cada amostra. Ela concentra o esforço onde o integrando importa, o que ajuda quando eventos raros dominam.

## O peso

O estimador calcula a média de \(f(X)p(X)/q(X)\) com \(X\sim q\). A razão \(p/q\) é a razão de verossimilhança ou peso.

## Variância

A variância é pequena quando q se assemelha ao integrando multiplicado por p. Uma proposta com caudas mais finas que o integrando dá variância infinita.

## Diagnósticos

O tamanho efetivo da amostra é \((\sum w_i)^{2}/\sum w_i^{2}\). Ele cai abaixo de n quando poucos pesos dominam.

Para verificar seu entendimento, forme a razão de verossimilhança, faça a proposta corresponder ao integrando e calcule o tamanho efetivo.

A amostragem por importância funciona quando a proposta tem o formato daquilo que está sendo medido.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
