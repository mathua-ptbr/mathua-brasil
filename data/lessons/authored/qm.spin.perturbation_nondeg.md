# Teoria de perturbação não degenerada independente do tempo

Apenas alguns hamiltonianos — o poço infinito, o oscilador harmônico e o átomo de hidrogênio — têm solução em forma fechada. Sistemas reais quase sempre incluem pequenos termos extras, como campos elétricos externos (deslocamento de Stark), termos anarmônicos de ligação ($\beta x^4$) ou defeitos no piso do potencial. A teoria de perturbação de Rayleigh-Schrödinger independente do tempo expande autovalores e autoestados de $\hat{H} = \hat{H}_0 + \lambda\hat{H}'$ em potências de $\lambda$, fornecendo deslocamentos de energia precisos diretamente a partir dos elementos de matriz de $\hat{H}'$ na base não perturbada conhecida.

## Deslocamento de energia em primeira ordem ($E_n^{(1)} = \langle n^{(0)}|\hat{H}'|n^{(0)}\rangle$)

Em ordem dominante, um nível não degenerado se desloca pelo valor esperado da perturbação no estado não perturbado: $E_n^{(1)} = \langle n^{(0)}|\hat{H}'|n^{(0)}\rangle$. Qualquer perturbação ímpar (como $-q\mathcal{E}x$) dá $E_n^{(1)} = 0$ em todo autoestado de paridade definida, exigindo a teoria de segunda ordem.

## Correção de energia em segunda ordem e repulsão de níveis

Os deslocamentos de segunda ordem somam acoplamentos virtuais com todos os $m \neq n$: $E_n^{(2)} = \sum_{m\neq n} |\langle m^{(0)}|\hat{H}'|n^{(0)}\rangle|^2 / (E_n^{(0)} - E_m^{(0)})$. Níveis mais altos empurram $E_n$ para baixo, enquanto níveis mais baixos empurram $E_n$ para cima (repulsão de níveis); consequentemente, o estado fundamental sempre obedece $E_0^{(2)} \le 0$.

## Mistura de função de onda em primeira ordem e critério de validade

O estado perturbado mistura outros níveis como $|n^{(1)}\rangle = \sum_{m\neq n} [H'_{mn}/(E_n^{(0)} - E_m^{(0)})]|m^{(0)}\rangle$. A teoria de perturbação exige mistura pequena: $|H'_{mn}| \ll |E_n^{(0)} - E_m^{(0)}|$ para todo $m \neq n$.

## Definição

Para $\hat{H} = \hat{H}_0 + \hat{H}'$ ($\mathrm{J}$ ou $\mathrm{eV}$) com $\hat{H}_0|n^{(0)}\rangle = E_n^{(0)}|n^{(0)}\rangle$ não degenerado e $H'_{mn} = \langle m^{(0)}|\hat{H}'|n^{(0)}\rangle$:
$$E_n^{(1)} = H'_{nn}, \qquad E_n^{(2)} = \sum_{m \neq n}\frac{|H'_{mn}|^2}{E_n^{(0)} - E_m^{(0)}}, \qquad |n^{(1)}\rangle = \sum_{m \neq n}\frac{H'_{mn}}{E_n^{(0)} - E_m^{(0)}}|m^{(0)}\rangle.$$

## Dedução

Expanda $E_n = E_n^{(0)} + \lambda E_n^{(1)} + \lambda^2 E_n^{(2)} + \dots$ e $|n\rangle = |n^{(0)}\rangle + \lambda|n^{(1)}\rangle + \dots$ com $\langle n^{(0)}|n^{(k)}\rangle = 0$ ($k \ge 1$) dentro de $(\hat{H}_0 + \lambda\hat{H}')|n\rangle = E_n|n\rangle$. Em $\mathcal{O}(\lambda^1)$, $(\hat{H}_0 - E_n^{(0)})|n^{(1)}\rangle = (E_n^{(1)} - \hat{H}')|n^{(0)}\rangle$. Projetando sobre $\langle n^{(0)}|$ obtém-se $E_n^{(1)} = H'_{nn}$; projetando sobre $\langle m^{(0)}|$ ($m \neq n$) obtém-se $\langle m^{(0)}|n^{(1)}\rangle = H'_{mn}/(E_n^{(0)} - E_m^{(0)})$. Projetando $\mathcal{O}(\lambda^2)$ sobre $\langle n^{(0)}|$ obtém-se $E_n^{(2)} = \langle n^{(0)}|\hat{H}'|n^{(1)}\rangle = \sum_{m\neq n} |H'_{mn}|^2/(E_n^{(0)} - E_m^{(0)})$.

## Exemplo resolvido

Níveis não perturbados $E_1^{(0)} = 0$, $E_2^{(0)} = 4.0\,\mathrm{eV}$ e $E_3^{(0)} = 10.0\,\mathrm{eV}$ sofrem $H'_{11} = 0.20\,\mathrm{eV}$, $H'_{21} = 0.40\,\mathrm{eV}$ e $H'_{31} = 0.50\,\mathrm{eV}$. Encontre $E_1$ até segunda ordem.

1. Primeira ordem: $E_1^{(1)} = +0.20\,\mathrm{eV}$.
2. Segunda ordem:
$$E_1^{(2)} = \frac{0.40^2}{0 - 4.0} + \frac{0.50^2}{0 - 10.0} = -0.040 - 0.025 = -0.065\,\mathrm{eV} < 0.$$
Verificação de unidades: $\mathrm{eV^2}/\mathrm{eV} = \mathrm{eV}$. Total: $E_1 \approx 0.135\,\mathrm{eV}$.

## Casos limites e validade

Quando $\lambda \to 0$, $E_n^{(1)} \propto \lambda \to 0$ e $E_n^{(2)} \propto \lambda^2 \to 0$. Para um oscilador harmônico quântico (QHO) em um campo elétrico uniforme $-q\mathcal{E}\hat{x}$, $E_n^{(2)} = -q^2\mathcal{E}^2/(2 m\omega^2)$ é exato em todas as ordens. Quando os estados acoplados se tornam degenerados ($E_m^{(0)} = E_n^{(0)}$ com $H'_{mn} \neq 0$), os denominadores divergem e a teoria de perturbação degenerada é necessária.

### Erro comum

Um erro clássico de sinal é escrever $E_m^{(0)} - E_n^{(0)}$ no denominador em vez de $E_n^{(0)} - E_m^{(0)}$, empurrando falsamente o estado fundamental para cima. Sempre verifique que $E_0^{(2)} \le 0$.

## Conceitos relacionados

Esta aula se baseia em Operadores hermitianos e medição espectral e Séries de potências. Ela leva diretamente à Teoria de perturbação degenerada e estrutura fina.
