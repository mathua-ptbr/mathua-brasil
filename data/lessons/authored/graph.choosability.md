# Escolhabilidade

A escolhabilidade pergunta qual é o menor tamanho de lista que garante uma escolha de cores distintas a partir de listas arbitrárias.

## A definição

Um grafo é \(k\)-escolhível quando toda atribuição de listas de tamanho \(k\) admite uma coloração própria que escolhe uma cor de cada lista. A escolhabilidade \(\mathrm{ch}(G)\) é o menor \(k\) com essa propriedade.

## Relação com o número cromático

Todo grafo satisfaz \(\chi(G)\le\mathrm{ch}(G)\), pois uma lista comum de tamanho \(\chi(G)\) se reduz à coloração usual. A igualdade pode falhar, e as menores falhas são os grafos bipartidos completos.

## Valores básicos

Um caminho é 2-escolhível, um ciclo par é 2-escolhível e um ciclo ímpar é 3-escolhível. O grafo completo \(K_n\) tem escolhabilidade \(n\), pois todas as listas podem ser idênticas.

Para verificar seu entendimento, atribua uma lista a cada vértice, use listas idênticas e colore um caminho a partir das listas.

Listas são mais difíceis do que uma paleta compartilhada, e a diferença entre os dois números é real.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
