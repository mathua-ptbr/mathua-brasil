# Teorema de Dini

O teorema de Dini eleva a convergência pontual à convergência uniforme sob uma hipótese de monotonicidade. É o caminho padrão de um limite pontual para um limite uniforme em um intervalo compacto.

## Convergência monótona de funções

Seja \(f_n\) contínua em um conjunto compacto e crescente pontualmente para uma \(f\) contínua. Então \(f_n \to f\) uniformemente. Em \([0, 1/2]\) as funções \(t^n\) crescem para 0, e o supremo de \(t^n\) é \((1/2)^n\), que tende a 0.

## Compacidade

A demonstração cobre o conjunto compacto por finitos intervalos nos quais \(f - f_n\) já é pequeno em um ponto. A compacidade transforma o controle pontual em uma cobertura finita. Em cada etapa, o crescimento de \(f_n\) transporta a pequenez daquele ponto para toda uma vizinhança.

## Por que a monotonicidade é necessária

Sem monotonicidade a conclusão falha. As funções \(g_n(t) = \max(0, 1 - |nt - 1|)\) são contínuas. Cada uma sobe até a altura 1 perto de \(t = 1/n\) e tende a 0 em todo ponto de \([0,1]\). A convergência não é uniforme, porque o supremo permanece em 1. O limite aqui é contínuo, então a compacidade sozinha não ajuda.

O teorema de Dini troca uma hipótese de monotonicidade por uma conclusão uniforme, e a "onda móvel" mostra que essa troca é necessária.
