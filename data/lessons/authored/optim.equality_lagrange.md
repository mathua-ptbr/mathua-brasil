# Otimização com restrições de igualdade

Uma restrição de igualdade remove direções do conjunto viável, de modo que o gradiente não precisa mais se anular em um mínimo com restrição. Em vez disso, o gradiente deve ser uma combinação linear dos gradientes das restrições. Os coeficientes são os multiplicadores de Lagrange, e resolver o sistema resultante fornece os candidatos.

## Resolvendo um problema de duas variáveis

Escreva a lagrangiana, derive em relação a cada variável e a cada multiplicador, e iguale as derivadas a zero. As equações dos multiplicadores reproduzem a restrição. Resolver o sistema fornece os pontos estacionários da lagrangiana, que são os candidatos com restrição. Substituí-los de volta na função objetivo os classifica.

## Testando um multiplicador

Um multiplicador é válido quando as equações de estacionariedade se verificam com ele e a restrição é satisfeita. Seu sinal é livre para uma restrição de igualdade, o que o distingue de um multiplicador de desigualdade. Um multiplicador calculado que não satisfaz as equações indica um erro de álgebra, não um ótimo diferente.

## Classificando um ponto com restrição

A condição de segunda ordem envolve a hessiana da lagrangiana restrita ao espaço tangente das restrições. A definição positiva nesse subespaço fornece um mínimo com restrição. Ignorar a restrição e testar a hessiana completa pode classificar incorretamente um ponto, porque as direções que saem da restrição são irrelevantes.

As restrições de igualdade são o caso com restrição mais simples. A regra dos multiplicadores e o teste de segunda ordem restrito são a referência para o caso de desigualdade que se segue.
