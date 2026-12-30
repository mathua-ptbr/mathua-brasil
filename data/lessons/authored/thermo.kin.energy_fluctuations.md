# Flutuações de energia e capacidade térmica em ensembles canônicos

No ensemble canônico, a energia não é fixa: trocas aleatórias de calor com o reservatório fazem a energia instantânea $E$ de um sistema flutuar continuamente em torno de sua média $\langle E \rangle = U$. Um teorema notável relaciona o tamanho dessas flutuações microscópicas diretamente a uma função de resposta macroscópica — a capacidade térmica $C_V$. Para corpos macroscópicos, as flutuações relativas diminuem como $1/\sqrt{N} \sim 10^{-12}$, o que prova por que os ensembles canônico e microcanônico fornecem a mesma termodinâmica.

## Relação entre variância da energia e capacidade térmica

Tomando a segunda derivada de $\ln Z$ em relação a $\beta = 1/(k_B T)$ obtém-se a variância exata da energia:
$$\sigma_E^2 = \langle E^2 \rangle - \langle E \rangle^2 = \left(\frac{\partial^2 \ln Z}{\partial \beta^2}\right)_V = -\left(\frac{\partial U}{\partial \beta}\right)_V = k_B T^2 C_V.$$
Como a variância é estritamente não negativa, essa identidade prova microscopicamente que $C_V \ge 0$ para todo sistema canônico.

## Escala da flutuação relativa de energia 1/sqrt(N)

Como tanto $U \propto N$ quanto $C_V \propto N$ são extensivos, a flutuação quadrática média da energia escala como $\sigma_E \propto \sqrt{N}$, de modo que a **flutuação relativa** tende a zero quando $N \to \infty$:
$$\frac{\sigma_E}{U} = \frac{\sqrt{k_B T^2 C_V}}{U} \propto \frac{1}{\sqrt{N}}.$$
Para um gás ideal monoatômico ($U = \frac{3}{2}Nk_B T$, $C_V = \frac{3}{2}Nk_B$), $\sigma_E / U = \sqrt{2/(3N)}$.

## Variância de energia em sistema discreto de dois níveis e suscetibilidade

Para um sistema de dois níveis ($E \in \{0, \Delta\}$) com probabilidades $P_0$ e $P_1 = 1 - P_0$, a variância de Bernoulli fornece $\sigma_E^2 = \Delta^2 P_0 P_1$. Dividindo por $k_B T^2$ obtém-se a **capacidade térmica de Schottky**:
$$C_V = k_B (\beta \Delta)^2 \frac{e^{\beta \Delta}}{(e^{\beta \Delta} + 1)^2},$$
que atinge um pico próximo de $k_B T \approx 0,42\Delta$ e se anula tanto em $T \to 0$ quanto em $T \to \infty$.

## Definição

A **variância da energia** $\sigma_E^2 = \langle (E - U)^2 \rangle$ tem unidade SI $\text{J}^2$, o **desvio padrão** $\sigma_E$ tem unidade $\text{J}$, a **capacidade térmica a volume constante** $C_V = (\partial U/\partial T)_V$ tem unidade $\text{J/K}$ e a **flutuação relativa** $\sigma_E / U$ é adimensional.

## Dedução

Parta de $U = -\partial(\ln Z)/\partial\beta = \frac{1}{Z}\sum_i E_i e^{-\beta E_i}$ e derive mais uma vez em relação a $\beta$:
$$-\frac{\partial U}{\partial \beta} = \frac{1}{Z}\sum_i E_i^2 e^{-\beta E_i} - \left(\frac{1}{Z}\sum_i E_i e^{-\beta E_i}\right)^2 = \langle E^2 \rangle - \langle E \rangle^2 = \sigma_E^2.$$
Usando a regra da cadeia $\frac{\partial}{\partial \beta} = \frac{dT}{d\beta}\frac{\partial}{\partial T} = -k_B T^2 \frac{\partial}{\partial T}$, converte-se $-\partial U/\partial\beta$ em $k_B T^2 (\partial U/\partial T)_V = k_B T^2 C_V$, provando que $\sigma_E^2 = k_B T^2 C_V$.

## Exemplo resolvido

Considere um pequeno aglomerado de $N = 600$ átomos de gás ideal monoatômico ($C_V = \frac{3}{2}Nk_B$, $U = \frac{3}{2}Nk_B T$) em contato térmico com um banho a $T = 300\text{ K}$. Encontre a flutuação relativa de energia $\sigma_E / U$ e a razão $\sigma_E / (k_B T)$.

Substitua $C_V = \frac{3}{2}Nk_B = 900\,k_B$ e $U = 900\,k_B T$:
$$\frac{\sigma_E}{k_B T} = \sqrt{\frac{C_V}{k_B}} = \sqrt{900} = 30,0,$$
$$\frac{\sigma_E}{U} = \sqrt{\frac{2}{3N}} = \sqrt{\frac{2}{1800}} = \sqrt{\frac{1}{900}} = \frac{1}{30} \approx 0,0333\text{ (3,33\%)}.$$
Verificação dimensional: $\sqrt{k_B T^2 (k_B)} / (k_B T) = 1$, adimensional. Para $N = 6 \times 10^{23}$ átomos, isso cai para $1,05 \times 10^{-12}$.

## Casos limites e validade

Quando $N \to \infty$ (limite termodinâmico), $\sigma_E/U \to 0$, exceto exatamente em um ponto crítico de segunda ordem, onde $C_V$ diverge mais rápido que $N$. Quando $T \to 0$, $C_V \to 0$ pela terceira lei, de modo que $\sigma_E \to 0$ mais rápido que $T$. No ensemble canônico, $C_V$ nunca pode ser negativa, ao contrário de aglomerados microcanônicos isolados com autogravitação.

### Erro comum

Calcular $\sigma_E = k_B T^2 C_V$ sem extrair a raiz quadrada confunde a *variância* da energia ($\text{J}^2$) com o *desvio padrão* da energia ($\text{J}$). Verifique sempre as dimensões: $k_B T^2 C_V$ tem unidades $(\text{J/K})\cdot\text{K}^2\cdot(\text{J/K}) = \text{J}^2$.

## Conceitos relacionados

Esta aula se baseia em Função de partição canônica e energia livre e em Variância.
