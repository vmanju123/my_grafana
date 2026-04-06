import config from 'app/core/config';

export class CustomVariableSrv {
  private variables: any[] = [];

  constructor() {
    this.variables.push({ exp: '${__platformUrl}', value: config.platformUrl });
  }

  replaceVariables(target: string) {
    console.log('replaceVariables:', target, config.platformUrl);
    let newTarget = target;
    for (let i = 0; i < this.variables.length; i++) {
      const eachVar = this.variables[i];
      newTarget = newTarget.replace(eachVar.exp, eachVar.value);
    }
    return newTarget;
  }
}
