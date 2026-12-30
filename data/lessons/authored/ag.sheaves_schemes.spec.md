# Espectro de um anel

O espectro de um anel comutativo é o espaço dos ideais primos munido da topologia de Zariski, cujos conjuntos fechados são os primos que contêm um ideal. É o objeto geométrico associado a um anel arbitrário, incluindo anéis com nilpotentes, e seus pontos incluem pontos genéricos não fechados. O feixe de estrutura localiza o anel nos primos, de modo que os talos são anéis locais e o esquema registra tanto os ideais primos quanto a informação nilpotente.

## Definições e hipóteses

Seja $R$ um anel comutativo com 1. O espectro de $R$ é o conjunto
$$\operatorname{Spec}R=\{\mathfrak{p}\subset R:\mathfrak{p}\text{ é um ideal primo}\}.$$
A topologia de Zariski em $\operatorname{Spec}R$ tem como conjuntos fechados
$$V(I)=\{\mathfrak{p}\in\operatorname{Spec}R:I\subset\mathfrak{p}\}$$
para ideais $I\subset R$. Os abertos básicos são $D(f)=\{\mathfrak{p}:f\notin\mathfrak{p}\}$ para $f\in R$, e eles formam uma base porque $V(I)$ é a interseção dos complementos $D(f)$ para $f\in I$.

**Definição.** O feixe de estrutura $\mathcal{O}_{\operatorname{Spec}R}$ é determinado nos abertos básicos por $\mathcal{O}(D(f))=R_f$ com aplicações de restrição dadas pela localização, e os talos são $\mathcal{O}_{\operatorname{Spec}R,\mathfrak{p}}=R_{\mathfrak{p}}$. Um ponto $\mathfrak{p}$ é fechado exatamente quando é maximal: o fecho de $\{\mathfrak{p}\}$ é $V(\mathfrak{p})$, que é igual a $\{\mathfrak{p}\}$ precisamente para ideais maximais. O nilradical $\sqrt{(0)}$ é a interseção de todos os ideais primos, de modo que os elementos nilpotentes estão em todos os pontos do espectro.

## Teorema e demonstração

**Teorema.** Seja $R$ um anel comutativo. Então:
1. $\operatorname{Spec}R$ é quase compacto e tem uma base de abertos quase compactos $D(f)$.
2. $\mathcal{O}_{\operatorname{Spec}R}$ é um feixe de anéis com talo $R_{\mathfrak{p}}$ em $\mathfrak{p}$ e seções globais $\Gamma(\operatorname{Spec}R,\mathcal{O})\cong R$.
3. A aplicação $I\mapsto V(I)$ é uma bijeção que inverte a inclusão entre ideais radicais de $R$ e subconjuntos fechados de $\operatorname{Spec}R$.
4. $\operatorname{Spec}R$ é irredutível se e somente se o nilradical de $R$ é um ideal primo, equivalentemente $R$ tem um único ideal primo minimal.

**Esboço da demonstração.** Os abertos $D(f)$ satisfazem $D(f)\cap D(g)=D(fg)$ e $D(f)\cup D(g)=D((f,g))$ nas construções de cobertura, e a quase compacidade segue porque qualquer cobertura por abertos básicos pode ser refinada para um número finito deles, já que o ideal gerado pelos $f$'s correspondentes não é próprio a menos que seja o ideal unitário. A condição de feixe em uma cobertura por $D(f_i)$ usa localizações e a igualdade $(R_{f_i})_{f_j}=(R_{f_if_j})$; a compatibilidade de colagem se reduz à exatidão da sequência de localização ordenada, e as seções globais reconstroem $R$ a partir das frações locais. Para o enunciado sobre radicais, $\sqrt I$ é a interseção de todos os ideais primos que contêm $I$, e essa interseção é um ideal radical, o que fornece a bijeção que inverte a ordem entre ideais radicais e subconjuntos fechados. Essa derivação mostra como as localizações da teoria dos anéis codificam simultaneamente a topologia e o feixe.

A inclusão de ideais primos é invertida: $I\subset J$ implica $V(J)\subset V(I)$.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Para o anel $R=\mathbb{Z}/6\mathbb{Z}\cong\mathbb{F}_2\times\mathbb{F}_3$, os ideais primos de $R$ correspondem aos ideais primos de $\mathbb{Z}$ que contêm $6\mathbb{Z}$, a saber, $(2)$ e $(3)$. Suas imagens em $R$ são os dois ideais primos: o ideal $(2)/(6)$ tem quociente $\mathbb{F}_2$ e o ideal $(3)/(6)$ tem quociente $\mathbb{F}_3$. Ambos os pontos são fechados, a topologia é discreta, os talos são $\mathbb{F}_2$ e $\mathbb{F}_3$ e o anel das seções globais é $\mathbb{F}_2\times\mathbb{F}_3\cong\mathbb{Z}/6\mathbb{Z}$.

**Contraexemplo.** O anel $R=k[\varepsilon]/(\varepsilon^2)$ tem exatamente um ideal primo $(\varepsilon)$, de modo que $\operatorname{Spec}R$ é topologicamente um único ponto. Seu quociente reduzido $R_{\mathrm{red}}=k$ tem o mesmo espectro de um ponto, mas os feixes de estrutura diferem: o talo no único ponto é o próprio $R$ com nilpotente não nulo $\varepsilon$, e não o corpo $k$. Assim, o funtor espectro não é injetor sobre anéis quando há nilpotentes, e a estrutura de esquema registra o nilpotente.

**Erro comum.** Os estudantes frequentemente pensam que os pontos de $\operatorname{Spec}R$ são apenas ideais maximais. Para $R=\mathbb{Z}$, o ideal nulo $(0)$ é um ideal primo e é o ponto genérico do espectro, cujo fecho é todo o $\operatorname{Spec}\mathbb{Z}$; apenas os ideais primos $(p)$ são pontos fechados. Ignorar os primos não maximais perde os pontos genéricos que tornam os espectros componentes irredutíveis e as localizações geometricamente significativas.

## Conceitos relacionados

Esta aula se apoia na teoria dos anéis, na localização e em feixes. Ela conduz diretamente a esquemas, morfismos afins, produtos fibrados e cohomologia de feixes em variedades projetivas e afins.
