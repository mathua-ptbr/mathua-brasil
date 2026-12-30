# Completude

**Espaço completo:** Um espaço métrico é completo quando toda sequência de Cauchy converge para um ponto do espaço. A propriedade de Cauchy diz respeito aos termos ficando próximos uns dos outros; a completude é a garantia de que isso é suficiente para assegurar um limite dentro do espaço.

## Sequências de Cauchy não nomeiam seu limite

Uma sequência de Cauchy satisfaz a condição de tolerância sem referência a um alvo: para todo $\varepsilon$ existe um $N$ a partir do qual quaisquer dois termos estão dentro de $\varepsilon$. Toda sequência convergente é de Cauchy, mas a recíproca pode falhar quando o espaço tem lacunas.

## Resolvido: os racionais não são completos

1. Aproxime $\sqrt{2}$ por racionais: 1; 1,4; 1,41; 1,414 e assim por diante.
2. Os termos ficam arbitrariamente próximos uns dos outros, então a sequência é de Cauchy em $\mathbb{Q}$.
3. Seu limite é $\sqrt{2}$, que não é racional, então a sequência não tem limite em $\mathbb{Q}$.

A completude de $\mathbb{Q}$ preenche exatamente essas lacunas e produz $\mathbb{R}$.

## Compacto implica completo

Uma sequência de Cauchy em um espaço métrico compacto tem uma subsequência convergente, porque todo espaço métrico compacto é sequencialmente compacto. A sequência de Cauchy inteira então converge para o mesmo limite: uma vez que a cauda está próxima de si mesma e um termo está próximo do limite, todo termo posterior está próximo do limite. Assim, espaços compactos são completos, enquanto espaços completos não precisam ser compactos.
