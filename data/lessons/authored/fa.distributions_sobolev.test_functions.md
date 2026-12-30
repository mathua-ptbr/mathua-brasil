# Funções teste

Funções teste são funções suaves com suporte compacto. Elas são as sondas contra as quais as distribuições são definidas, encolhem sob molificação e são densas em espaços de Sobolev e de Lebesgue em domínios adequados.

## Funções suaves com suporte compacto e suportes

Seja $\Omega\subseteq\mathbb{R}^n$ um conjunto aberto. O espaço $C_c^\infty(\Omega)$ consiste nas funções $\varphi:\Omega\to\mathbb{C}$ que são infinitamente diferenciáveis e cujo suporte $\operatorname{supp}\varphi=\overline{\{x:\varphi(x)\ne0\}}$ é um subconjunto compacto de $\Omega$. O suporte é o fecho do conjunto dos pontos onde a função é não nula, não o próprio conjunto dos pontos não nulos. Existem funções de saliência padrão: para $|x|<1$ tome $\varphi(x)=\exp(-1/(1-|x|^2))$ e $\varphi(x)=0$ para $|x|\ge1$; então $\varphi\in C_c^\infty(\mathbb{R}^n)$ com suporte igual à bola unitária fechada. O espaço $C_c^\infty(\Omega)$ não é vazio para nenhum aberto não vazio $\Omega$, pois pode-se reescalar e transladar uma função de saliência para dentro de uma pequena bola contida em $\Omega$. Uma função com suporte em um intervalo compacto $[a,b]\subset\mathbb{R}$ tem comprimento de suporte $b-a$; com $a=6$ e $b=23$ o comprimento é 17. Produtos, derivadas e combinações lineares de funções teste permanecem em $C_c^\infty(\Omega)$, e o suporte de uma derivada está contido no suporte da função original.

## Molificadores e escalonamento

Seja $\eta\in C_c^\infty(\mathbb{R}^n)$ não negativa com $\int\eta=1$ e suporte na bola unitária. Para $\varepsilon>0$ defina $\eta_\varepsilon(x)=\varepsilon^{-n}\eta(x/\varepsilon)$.

## Teorema

Então $\eta_\varepsilon\in C_c^\infty(\mathbb{R}^n)$, $\int\eta_\varepsilon=1$ e $\operatorname{supp}\eta_\varepsilon\subseteq\{x:|x|\le\varepsilon\}$.

### Esboço da prova

O fator $\varepsilon^{-n}$ compensa a mudança de variáveis de modo que a integral permaneça 1, enquanto a altura pontual escala por $\varepsilon^{-n}$: se o pico não escalonado é $A=1000$ e $\varepsilon=5$ em $\mathbb{R}^3$, o novo pico é $1000/5^3=8$.

## Exemplo resolvido

Para uma caixa de suporte retangular $[-a,a]\times[-b,b]$ reescalada por $\varepsilon$, a área é $(2\varepsilon a)(2\varepsilon b)=4ab\varepsilon^2$; com $a=5$, $b=1$ e $\varepsilon=6$ isso dá $4\cdot5\cdot1\cdot36=720$. Para todo multi-índice $\alpha$ a derivada escala como $\partial^\alpha\eta_\varepsilon(x)=\varepsilon^{-n-|\alpha|}(\partial^\alpha\eta)(x/\varepsilon)$. Para $f\in C(\mathbb{R}^n)$ a convolução $f*\eta_\varepsilon$ converge uniformemente para $f$ em conjuntos compactos, e para $f\in C^\infty$ o mesmo vale para todas as derivadas em conjuntos compactos.

## Propriedades de localização e densidade

Funções teste permitem localizar integrações e integrar por partes sem termos de fronteira. Se $\varphi\in C_c^\infty(\Omega)$, então o termo de fronteira no teorema da divergência se anula porque $\varphi$ e todas as suas derivadas são nulas perto de $\partial\Omega$. Usando escalonamentos e somas de funções de saliência, constroem-se partições da unidade subordinadas a coberturas abertas localmente finitas de um conjunto compacto. Em $\mathbb{R}^n$ o espaço $C_c^\infty(\mathbb{R}^n)$ é denso em $L^p(\mathbb{R}^n)$ para $1\le p<\infty$ e nos espaços de Sobolev $W^{k,p}(\mathbb{R}^n)$; em um domínio limitado suave, são necessárias hipóteses de extensão ou de regularidade de fronteira para a densidade em $W^{k,p}(\Omega)$. A prova em $\mathbb{R}^n$ trunca $f$ com uma função de corte com suporte em uma bola grande e convolui com $\eta_\varepsilon$, usando aproximação por funções simples para $L^p$ e controle das derivadas para a regularidade de Sobolev. Essa densidade é a razão pela qual as derivadas fracas podem ser testadas contra funções suaves com suporte compacto.

## Contraexemplo

A função característica $\chi_{[0,1]}$ em $\mathbb{R}$ tem suporte compacto e pertence a $L^\infty(\mathbb{R})$, mas não é uma função teste: ela tem descontinuidades de salto em 0 e 1 e não é sequer contínua, muito menos infinitamente diferenciável. Na direção oposta, uma função analítica real com suporte compacto em $\mathbb{R}$ é identicamente nula pelo teorema da identidade, de modo que as funções de saliência suaves com suporte compacto de $C_c^\infty$ não podem ser substituídas por funções analíticas. A suavidade sem analiticidade é exatamente o que permite suporte compacto não trivial.

### Erro comum

Confundir o conjunto dos pontos não nulos $\{x:\varphi(x)\ne0\}$ com o suporte, que é o seu fecho, ou supor que toda função integrável com suporte compacto é uma função teste. A definição exige que todas as derivadas parciais de todas as ordens existam e sejam contínuas, de modo que funções escada e picos do tipo delta são excluídos.

## Conceitos relacionados

Esta aula se apoia em funções suaves, compacidade e integração de Lebesgue. Ela prepara Distribuições, Derivadas distribucionais e Espaços de Sobolev em domínios.
