# Completude métrica de variedades riemannianas

A completude métrica significa que toda sequência de Cauchy converge na variedade. É uma propriedade global e é equivalente à completude geodésica para variedades riemannianas conexas pelo teorema de Hopf-Rinow.

## Definição

Uma variedade riemanniana $(M,g)$ é metricamente completa se toda sequência de Cauchy no espaço métrico $(M,d_g)$ converge para um ponto de $M$. Ela é geodesicamente completa se toda geodésica pode ser estendida a uma geodésica definida para todo $t\in\mathbb R$. Um subconjunto fechado de um espaço métrico completo é completo; uma variedade riemanniana compacta é completa porque todo espaço métrico compacto é completo. A bola unitária aberta e o plano perfurado com suas métricas euclidianas são modelos incompletos.

## Teorema e demonstração

**Teorema.** Para uma variedade riemanniana conexa $(M,g)$, a completude métrica é equivalente à completude geodésica: toda sequência de Cauchy com respeito a $d_g$ converge se e somente se toda geodésica maximal se estende para todos os tempos reais. Essa equivalência é o núcleo do teorema de Hopf-Rinow. Subconjuntos fechados e limitados são compactos em variedades riemannianas completas.

**Esboço da demonstração.** Se as geodésicas são completas, então todo vetor tangente $v\in T_pM$ produz uma geodésica definida até o tempo um, de modo que $\exp_p$ está definida em todo $T_pM$. Para qualquer sequência de Cauchy, use a aplicação exponencial e a compacidade local das bolas fechadas em $T_pM$ para extrair uma subsequência convergente ao longo de direções de geodésicas minimizantes; estimativas euclidianas locais mostram que o limite está em $M$. Reciprocamente, se uma geodésica maximal para em tempo finito sem atingir a fronteira da variedade, seus valores de parâmetro formam uma sequência de Cauchy cujo limite seria um ponto onde a existência local estende a geodésica, uma contradição. Logo, a completude força a extensão geodésica. O enunciado de compacidade de fechados limitados segue cobrindo a variedade com um número finito de bolas coordenadas e usando compacidade local e coordenadas normais.

## Exemplo resolvido

Em uma esfera redonda de raio $R$, a completude decorre da compacidade, e toda geodésica se estende indefinidamente. Um círculo máximo completo tem comprimento $2\pi R$, então em $R=3$ o período é $6\pi$. No plano euclidiano perfurado $\mathbb R^2\setminus\{0\}$, a sequência $(1/n,0)$ é de Cauchy porque suas distâncias dois a dois tendem a zero, mas não tem limite no plano perfurado, então o espaço é incompleto. A geodésica radial a distância 2 da origem não pode atingir a origem ausente, ainda que seu comprimento radial restante fosse 2.

## Contraexemplo

O intervalo aberto $(0,1)$ com a métrica usual é limitado e toda geodésica da forma $\gamma(t)=t$ permanece dentro dele apenas por tempo limitado, enquanto a sequência $1/n$ é de Cauchy com limite 0 fora do espaço. Assim, limitação não implica completude. O plano perfurado também mostra que a completude pode falhar ao se remover um único ponto.

## Equívocos comuns

Espaços métricos limitados não precisam ser completos; a compacidade, e não a limitação, garante a completude. Um subconjunto fechado de um espaço métrico completo é completo, mas um subconjunto aberto geralmente não é. Além disso, a completude geodésica é uma afirmação sobre todos os tempos de parâmetro reais, não apenas sobre a existência local.

## Conceitos relacionados

Baseia-se em comprimento e distância, além de completude métrica. Conduz ao teorema de Hopf-Rinow e aos teoremas de comparação.
