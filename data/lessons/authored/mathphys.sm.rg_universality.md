# Pontos fixos do RG, dimensões de escala e universalidade

Uma das descobertas mais profundas da física do século XX é a **universalidade**: pontos críticos líquido-vapor, ferromagnetos uniaxiais e transições em ligas binárias compartilham exatamente os mesmos expoentes críticos ($\alpha, \beta, \gamma, \delta, \nu, \eta$), apesar de átomos e interações microscópicas completamente diferentes. O grupo de renormalização de Wilson explica a universalidade geometricamente: linearizar a transformação suave do RG $\mathcal{R}_b$ em torno de um ponto fixo crítico instável $K^{*}$ divide o espaço de acoplamentos em um número minúsculo de direções instáveis **relevantes** ($y_i > 0$, tipicamente temperatura e campo magnético) e infinitas direções estáveis **irrelevantes** ($y_i < 0$) que decaem a zero sob o coarse graining! Todos os modelos microscópicos na bacia de atração do mesmo ponto fixo compartilham expoentes críticos idênticos, determinados unicamente pelos autovalores $b^{y_i}$ do jacobiano linearizado do RG $D\mathcal{R}_b(K^{*})$.

## Fluxo linearizado do RG, autovalores e dimensões de escala

Próximo a um ponto fixo crítico $K^{*} = \mathcal{R}_b(K^{*})$ no espaço de acoplamentos, escreva $K = K^{*} + \delta K$ e linearize: $\delta K' = M_b\,\delta K + O(\|\delta K\|^2)$, onde $M_b = D\mathcal{R}_b(K^{*})$. Como a composição de duas reescalas do RG obedece à lei de semigrupo $M_{b_1 b_2} = M_{b_1} M_{b_2}$, os autovalores de $M_b$ assumem a forma de lei de potência $\lambda_i = b^{y_i}$, definindo os **expoentes de escala do RG** $y_i = \frac{\ln \lambda_i}{\ln b}$ (os campos de escala $u_i$ obedecem $u_i' = b^{y_i} u_i$). Os autovetores classificam-se em três tipos:
- **Relevantes** ($y_i > 0$, $\lambda_i > 1$): as perturbações crescem sob o coarse graining e devem ser ajustadas a zero para atingir a criticalidade (por exemplo, temperatura reduzida $t$ com $y_t > 0$ e campo magnético $h$ com $y_h > 0$).
- **Irrelevantes** ($y_i < 0$, $|\lambda_i| < 1$): as perturbações encolhem sob o coarse graining, explicando por que detalhes microscópicos da rede não alteram os expoentes críticos!
- **Marginais** ($y_i = 0$, $\lambda_i = 1$): termos não lineares de ordem superior decidem a estabilidade e produzem correções logarítmicas.

## Deduzindo os expoentes críticos a partir de y_t e y_h

Em um ponto fixo padrão do tipo Ising com dois campos de escala relevantes — térmico $t$ (expoente $y_t > 0$) e magnético $h$ (expoente $y_h > 0$) — a parte singular da densidade de energia livre obedece à relação de escala homogênea $f_s(t, h) = b^{-d} f_s(b^{y_t} t,\, b^{y_h} h)$, enquanto o comprimento de correlação obedece $\xi(t, 0) = b\,\xi(b^{y_t} t, 0)$. Escolhendo o fator de escala $b = |t|^{-1/y_t}$, TODOS os expoentes críticos ficam imediatamente determinados em termos de $(d, y_t, y_h)$:
$$\nu = \frac{1}{y_t}, \qquad \alpha = 2 - \frac{d}{y_t}, \qquad \beta = \frac{d - y_h}{y_t}, \qquad \gamma = \frac{2y_h - d}{y_t}, \qquad \delta = \frac{y_h}{d - y_h}, \qquad \eta = 2 + d - 2y_h.$$

## Relações de hiperscaling e classes de universalidade

Como seis expoentes críticos $(\alpha, \beta, \gamma, \delta, \nu, \eta)$ são todos determinados por apenas DOIS números $(y_t, y_h)$ (mais a dimensão espacial $d$), eles obedecem a quatro identidades exatas de **escala e hiperscaling** em todos os modelos da classe de universalidade:
- **Rushbrooke**: $\alpha + 2\beta + \gamma = 2$;
- **Widom**: $\gamma = \beta(\delta - 1)$;
- **Fisher**: $\gamma = \nu(2 - \eta)$;
- **Josephson (hiperscaling)**: $2 - \alpha = d\nu$ (válida abaixo da dimensão crítica superior $d \le d_u = 4$ para Ising).

## Definição

Seja $K^{*}$ um ponto fixo de um mapa do RG $\mathcal{R}_b$ ($b > 1$) na dimensão espacial $d$, com jacobiano linearizado $M_b = D\mathcal{R}_b(K^{*})$ tendo autovalores $\lambda_i = b^{y_i}$. O expoente $y_i = \frac{\ln|\lambda_i|}{\ln b}$ é o **autovalor do RG** (dimensão de escala do acoplamento $u_i$); a **dimensão de escala do operador** do campo local conjugado $\mathcal{O}_i$ é $\Delta_i = d - y_i$. Um acoplamento é **relevante** se $y_i > 0$ ($\Delta_i < d$), **marginal** se $y_i = 0$ ($\Delta_i = d$) e **irrelevante** se $y_i < 0$ ($\Delta_i > d$).

## Teorema

**Teorema das Leis de Escala do RG.** Suponha que a densidade singular de energia livre $f_s(t, h)$ e o comprimento de correlação $\xi(t, 0)$ satisfaçam as relações de homogeneidade do RG
$$f_s(t, h) = b^{-d} f_s(b^{y_t} t,\, b^{y_h} h), \qquad \xi(t, 0) = b\,\xi(b^{y_t} t, 0)$$
para todo $b > 0$ com $y_t > 0$ e $d/2 < y_h < d$, e que $f_s(\pm 1, 0)$, $\partial_h f_s(-1, 0)$, $\partial_h^2 f_s(1, 0)$, $f_s(0, 1)$ e $\xi(1, 0)$ sejam finitos e não nulos. Então os expoentes críticos ($C \sim |t|^{-\alpha}$, $m \sim (-t)^{\beta}$, $\chi \sim |t|^{-\gamma}$, $m(0, h) \sim |h|^{1/\delta}$, $\xi \sim |t|^{-\nu}$) satisfazem:
$$\nu = \frac{1}{y_t}, \quad \alpha = 2 - \frac{d}{y_t}, \quad \beta = \frac{d - y_h}{y_t}, \quad \gamma = \frac{2y_h - d}{y_t}, \quad \delta = \frac{y_h}{d - y_h},$$
e obedecem automaticamente a Rushbrooke ($\alpha + 2\beta + \gamma = 2$), Widom ($\gamma = \beta(\delta - 1)$) e Josephson ($2 - \alpha = d\nu$).

## Demonstração

Faça $h = 0$ e escolha $b = |t|^{-1/y_t}$ de modo que $b^{y_t}|t| = 1$. Substituindo em $\xi(t, 0) = b\,\xi(b^{y_t}t, 0)$ obtém-se $\xi(t, 0) = |t|^{-1/y_t}\xi(\operatorname{sgn}(t), 0)$, provando imediatamente $\nu = 1/y_t$. Substituindo o mesmo $b = |t|^{-1/y_t}$ em $f_s(t, 0) = b^{-d} f_s(b^{y_t}t, 0)$ obtém-se $f_s(t, 0) = |t|^{d/y_t} f_s(\operatorname{sgn}(t), 0)$. Derivando duas vezes em relação a $t$ obtém-se o calor específico $C \sim \partial_t^2 f_s \sim |t|^{d/y_t - 2}$, o que dá $-\alpha = d/y_t - 2$, isto é, $\alpha = 2 - d/y_t = 2 - d\nu$ (hiperscaling de Josephson!).

Em seguida, derive $f_s(t, h) = b^{-d} f_s(b^{y_t}t, b^{y_h}h)$ uma e duas vezes em relação a $h$, e então faça $h = 0$:
$$m(t, 0) = -\frac{\partial f_s}{\partial h}(t, 0) = -b^{y_h - d} \partial_2 f_s(b^{y_t} t, 0), \qquad \chi(t, 0) = -\frac{\partial^2 f_s}{\partial h^2}(t, 0) = -b^{2y_h - d} \partial_2^2 f_s(b^{y_t} t, 0).$$
Escolhendo $b = |t|^{-1/y_t}$ obtém-se $m \sim (-t)^{(d - y_h)/y_t}$ (logo $\beta = (d - y_h)/y_t$) e $\chi \sim |t|^{-(2y_h - d)/y_t}$ (logo $\gamma = (2y_h - d)/y_t$). Na criticalidade $t = 0$, escolha $b = |h|^{-1/y_h}$ em $m(0, h) = -b^{y_h - d}\partial_2 f_s(0, b^{y_h}h)$ para obter $m(0, h) \sim |h|^{(d - y_h)/y_h}$, provando $1/\delta = (d - y_h)/y_h$, isto é, $\delta = y_h/(d - y_h)$.

Por fim, verifique Rushbrooke e Widom diretamente por álgebra:
$$\alpha + 2\beta + \gamma = \left(2 - \frac{d}{y_t}\right) + \frac{2d - 2y_h}{y_t} + \frac{2y_h - d}{y_t} = 2,$$
$$\beta(\delta - 1) = \frac{d - y_h}{y_t}\left(\frac{y_h}{d - y_h} - 1\right) = \frac{2y_h - d}{y_t} = \gamma.$$

## Exemplo resolvido

Considere a classe de universalidade exata do Ising 2D ($d = 2$), cujos autovalores exatos do RG de Onsager/CFT são $y_t = 1$ e $y_h = 15/8 = 1{,}875$. Calcule todos os seis expoentes críticos:
- $\nu = 1/y_t = 1$;
- $\alpha = 2 - 2/1 = 0$ (divergência logarítmica do calor específico);
- $\beta = (2 - 15/8)/1 = 1/8 = 0{,}125$;
- $\gamma = (30/8 - 2)/1 = 14/8 = 7/4 = 1{,}75$;
- $\delta = (15/8)/(1/8) = 15$;
- $\eta = 2 + 2 - 30/8 = 2/8 = 1/4 = 0{,}25$.
Verifique cada identidade de escala: Rushbrooke $0 + 2(0{,}125) + 1{,}75 = 2$, Widom $0{,}125(15 - 1) = 1{,}75 = \gamma$, Fisher $1(2 - 0{,}25) = 1{,}75 = \gamma$ e Josephson $2 - 0 = 2(1)$.

## Contraexemplo

A **lei de hiperscaling de Josephson** $2 - \alpha = d\nu$ **falha acima da dimensão crítica superior** $d > d_u = 4$ para a classe de universalidade do Ising $\phi^4$! Para $d = 5$, os expoentes de campo médio (ponto fixo gaussiano) tornam-se exatos: $\alpha = 0$, $\beta = 1/2$, $\gamma = 1$, $\delta = 3$, $\nu = 1/2$ e $\eta = 0$. Verificando Josephson obtém-se $2 - \alpha = 2 \neq 5(1/2) = 2{,}5 = d\nu$! Por que a hipótese do teorema falhou? Porque o acoplamento quártico $u$ é uma **variável perigosamente irrelevante** ($y_u = 4 - d < 0$): embora $u \to 0$ sob o RG, $f_s(t, h, u) \sim u^{-1}$ é singular em $u = 0$, violando a hipótese de que $f_s(\pm 1, 0, u)$ permanece finita e não nula no ponto fixo gaussiano $u^* = 0$!

### Erro comum

Os estudantes frequentemente substituem os expoentes de campo médio para $d > 4$ em $2 - \alpha = d\nu$ e concluem que o formalismo do RG falha acima de quatro dimensões, ou confundem o expoente de escala do acoplamento $y_i$ com a dimensão do operador $\Delta_i = d - y_i$. Verifique sempre se $y_i > 0$ (equivalente a $\Delta_i < d$) para a relevância; lembre-se de que Rushbrooke, Widom e Fisher ainda valem para TODO $d > 4$ ($0 + 2(1/2) + 1 = 2$) mesmo quando variáveis perigosamente irrelevantes violam o hiperscaling.

## Conceitos relacionados

Esta aula baseia-se no grupo de renormalização no espaço real e no coarse graining. Ela conecta fenômenos críticos em mecânica estatística diretamente à teoria de campos conformes e à liberdade assintótica em teoria quântica de campos.
