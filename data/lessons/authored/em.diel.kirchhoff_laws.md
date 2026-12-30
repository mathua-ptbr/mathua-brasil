# Leis dos nós e das malhas de Kirchhoff

Redes elétricas complexas com múltiplas fontes de tensão e ramos interligados nem sempre podem ser simplificadas por reduções de resistores em série e em paralelo. As duas leis de circuitos de Kirchhoff fornecem um arcabouço algébrico universal para resolver qualquer rede de corrente contínua ou quase estática de elementos concentrados. A lei dos nós expressa a conservação local da carga elétrica em cada nó do circuito, enquanto a lei das malhas expressa a natureza conservativa do potencial eletrostático ao longo de todo caminho fechado. Juntas, elas transformam um esquema físico de circuito em um sistema linear de equações para todas as correntes de ramo desconhecidas.

## Lei dos nós de Kirchhoff para correntes de ramo

Em qualquer nó (junção) do circuito onde ramos condutores se encontram e nenhuma carga se acumula, a soma das correntes que entram no nó é igual à soma das correntes que saem dele:
$$\sum I_{\text{in}} = \sum I_{\text{out}}, \qquad \text{equivalentemente } \sum_k I_k = 0$$
com correntes que entram tomadas como positivas e correntes que saem tomadas como negativas. Para um circuito com $N$ nós, exatamente $N - 1$ equações de nó são linearmente independentes.

## Corrente e tensão terminal em circuito de malha única

Ao longo de uma única malha fechada contendo baterias com forças eletromotrizes $\mathcal{E}_k$, resistências internas $r_k$ e resistores de carga externos $R_j$, percorra a malha em um sentido escolhido (horário ou anti-horário):
- Atravessar uma bateria de $-$ para $+$ soma $+\mathcal{E}$; de $+$ para $-$ subtrai $\mathcal{E}$.
- Atravessar um resistor no sentido suposto da corrente subtrai $I R$; contra a corrente soma $+I R$.
Para uma bateria de fem $\mathcal{E}$ e resistência interna $r$ alimentando uma carga $R$, $I = \mathcal{E}/(R + r)$ e a tensão terminal mensurável é $V_{\text{term}} = \mathcal{E} - I r$.

## Análise de correntes em rede CC de duas malhas

Em um circuito de duas malhas que compartilham um ramo central, atribua três correntes de ramo $I_1, I_2, I_3$ com setas de referência arbitrárias. Escreva uma equação de nó independente (por exemplo $I_1 + I_2 = I_3$) e duas equações de malha fechada independentes $\sum \Delta V = 0$. Resolver o sistema linear resultante $2 \times 2$ ou $3 \times 3$ fornece todas as correntes de ramo; um resultado numérico negativo significa simplesmente que a corrente real flui em sentido oposto ao da seta inicialmente desenhada.

## Definição

A **lei dos nós** de Kirchhoff (LKC) afirma que $\sum_k I_k = 0$ em cada nó (unidade SI $\text{A}$). A **lei das malhas** de Kirchhoff (LKT) afirma que $\sum_j \Delta V_j = 0$ ao longo de toda malha fechada do circuito (unidade SI $\text{V}$). A força eletromotriz $\mathcal{E}$ tem unidade SI volt ($\text{V} = \text{J/C}$) e representa o trabalho realizado por unidade de carga por uma fonte não eletrostática. Convenção de sinal passivo: percorrer um resistor no sentido da seta de corrente de referência registra uma queda de potencial $-I R$.

## Dedução

1. **Lei dos nós a partir da continuidade da carga:** Envolva um nó do circuito dentro de uma pequena superfície fechada $S$. A equação da continuidade fornece $\oint_S \mathbf{J}\cdot d\mathbf{A} = -dQ_{\text{nó}}/dt$. No limite de corrente estacionária concentrada, as junções dos fios têm capacitância desprezível, de modo que $dQ_{\text{nó}}/dt = 0$, restando $\sum I_{\text{out}} - \sum I_{\text{in}} = 0$.
2. **Lei das malhas a partir de campos conservativos:** Em circuitos estáticos ou de baixa frequência, nos quais a variação do fluxo magnético através da área da malha é desprezível ($\partial\Phi_B/\partial t \approx 0$), a lei de Faraday se reduz a $\oint \mathbf{E}\cdot d\mathbf{l} = 0$. Somar as variações de potencial em cada bateria e resistor concentrados ao longo do caminho fechado fornece, portanto, $\sum \Delta V_j = 0$.

## Exemplo resolvido

Considere um circuito de duas malhas com um resistor central compartilhado $R_3 = 4\,\Omega$. O ramo esquerdo tem bateria $\mathcal{E}_1 = 18\text{ V}$ e resistor em série $R_1 = 2\,\Omega$; o ramo direito tem bateria $\mathcal{E}_2 = 6\text{ V}$ e resistor em série $R_2 = 6\,\Omega$. Ambas as baterias têm seus terminais positivos no nó superior. Encontre a corrente $I_3$ que flui para baixo através de $R_3$.

1. Seja $I_1$ fluindo para cima pelo ramo esquerdo, $I_2$ fluindo para cima pelo ramo direito e $I_3 = I_1 + I_2$ fluindo para baixo pelo $R_3$ central.
2. Malha esquerda (horário): $18 - 2 I_1 - 4 I_3 = 0 \implies I_1 = 9 - 2 I_3$.
3. Malha direita (anti-horário): $6 - 6 I_2 - 4 I_3 = 0 \implies I_2 = 1 - \frac{2}{3} I_3$.
4. Substitua na lei dos nós $I_1 + I_2 = I_3$:
$$(9 - 2 I_3) + \left(1 - \frac{2}{3} I_3\right) = I_3 \implies 10 = \frac{11}{3} I_3 \implies I_3 = \frac{30}{11} \approx 2,73\text{ A}.$$
Verificação de unidades: $\text{V}/\Omega = \text{A}$. Verificando $I_1 = 9 - 60/11 = 39/11\text{ A}$ e $I_2 = 1 - 20/11 = -9/11\text{ A}$ (o que significa que $9/11\text{ A}$ na verdade entram na bateria de $6\text{ V}$, carregando-a) confirma $I_1 + I_2 = 30/11 = I_3$.

## Casos limites e validade

- **Limites de curto-circuito e circuito aberto:** Fazer $R \to 0$ em uma bateria fornece a corrente máxima de curto-circuito $I_{\text{cc}} = \mathcal{E}/r$ e $V_{\text{term}} = 0$; fazer $R \to \infty$ fornece $I = 0$ e $V_{\text{term}} = \mathcal{E}$.
- **Ruptura do regime quase estático:** Quando as dimensões do circuito se aproximam de uma fração significativa do comprimento de onda eletromagnético $\lambda = c/f$ ou quando um fluxo magnético fortemente variável no tempo atravessa a malha, $\oint \mathbf{E}\cdot d\mathbf{l} = -d\Phi_B/dt \neq 0$ e a análise distribuída de linhas de transmissão substitui a LKT simples.

### Erro comum

Inverter de forma inconsistente as convenções de sinal no meio da malha ao percorrer um resistor contra o sentido suposto da corrente, ou escrever uma terceira equação redundante da malha externa que é apenas a soma das duas equações das malhas internas em vez de usar a lei dos nós.

## Conceitos relacionados

Esta aula se apoia na lei de Ohm, resistividade e efeito Joule e em Resolução de sistemas com matrizes. Ela fornece a base para transitórios de carga e descarga de circuitos RC.
