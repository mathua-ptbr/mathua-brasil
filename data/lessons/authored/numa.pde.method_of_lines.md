# O método das linhas

O método das linhas discretiza primeiro o espaço e deixa o tempo contínuo. A equação diferencial parcial torna-se um sistema de equações diferenciais ordinárias que qualquer solucionador de EDOs pode avançar.

## Sistema semidiscreto

Cada nó interior contribui com uma equação para sua incógnita. Com n nós interiores, o sistema tem n componentes e uma matriz jacobiana em banda.

## Rigidez

A discretização da difusão produz autovalores espalhados por uma ampla faixa, de modo que o sistema é rígido. Solucionadores explícitos então precisam de passos muito pequenos.

## Escolha do solucionador

Solucionadores implícitos lidam com a rigidez, mas precisam de uma resolução de sistema linear por passo. Os erros espacial e temporal devem ser equilibrados.

Para verificar sua compreensão, discretize o espaço, inspecione os autovalores e equilibre ambos os erros.

O método das linhas transforma uma EDP em um sistema de EDOs rígido com estrutura.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se estabilizar, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
